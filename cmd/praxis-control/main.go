package main

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	identitybrowser "github.com/domainry/domainry-identity-sdk/browsergateway"
	"github.com/domainry/praxis-control/internal/composition/controlcommands"
	"github.com/domainry/praxis-control/internal/composition/databasehost"
	"github.com/domainry/praxis-control/internal/composition/guardclient"
	"github.com/domainry/praxis-control/internal/composition/httpservice"
	"github.com/domainry/praxis-control/internal/composition/identityclient"
	"github.com/domainry/praxis-control/internal/composition/noderegistry"
	"github.com/domainry/praxis-control/internal/composition/relayconnections"
	"github.com/domainry/praxis-control/internal/composition/runtimeconfiguration"
	"github.com/domainry/praxis-control/internal/composition/runtimeconnections"
	runtimecomposition "github.com/domainry/praxis-control/internal/composition/runtimecontrol"
	"github.com/domainry/praxis-control/internal/composition/runtimeidentityclient"
	"github.com/domainry/praxis-control/internal/composition/serviceprincipal"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	runtimehandlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	"github.com/domainry/praxis-control/internal/httpapi/artifactupload"
	"github.com/domainry/praxis-control/internal/httpapi/browseridentity"
	conversationhttp "github.com/domainry/praxis-control/internal/httpapi/conversation"
	"github.com/domainry/praxis-control/internal/httpapi/frontendmodule"
	runtimehttp "github.com/domainry/praxis-control/internal/httpapi/runtimecontrol"
	"github.com/domainry/praxis-control/internal/runtimebindings/artifactstore"
	"github.com/domainry/praxis-control/internal/runtimebindings/kubernetesdriver"
	"github.com/domainry/praxis-control/internal/runtimebindings/localdockerdriver"
	runtimebinding "github.com/domainry/praxis-control/internal/runtimebindings/runtimecontrol"
)

const servicePort = "31900"

func main() {
	if err := run(); err != nil {
		slog.Error("praxis-control stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	startupContext, cancelStartup := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelStartup()

	databaseConfig, err := databasehost.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	identityConfig, err := identityclient.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	transportTLS, err := controlTLSConfig(identityConfig.Development)
	if err != nil {
		return err
	}
	runtimeIdentityConfig, err := runtimeidentityclient.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	servicePrincipalConfig, err := serviceprincipal.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	nodeRegistryConfig, err := noderegistry.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	commandSigningConfig, err := controlcommands.ConfigFromEnvironment()
	if err != nil {
		return err
	}
	connectionPolicy, err := runtimeconnections.PolicyFromEnvironment(identityConfig.Development)
	if err != nil {
		return err
	}
	relayConfig, err := relayconnections.ConfigFromEnvironment(identityConfig.Development)
	if err != nil {
		return err
	}
	runtimeConfig, err := runtimeconfiguration.FromEnvironment(identityConfig.Development)
	if err != nil {
		return err
	}
	connectionRegistry, err := runtimeconnections.NewRegistry(connectionPolicy)
	if err != nil {
		return err
	}
	guardConfig, err := guardclient.ConfigFromEnvironment(identityConfig.Development)
	if err != nil {
		return err
	}
	guard, err := guardclient.Open(guardConfig)
	if err != nil {
		return err
	}
	host, err := databasehost.Open(startupContext, databaseConfig)
	if err != nil {
		return err
	}
	defer host.Close()
	migrations, err := databasehost.NewMigrationCoordinator(host)
	if err != nil {
		return err
	}
	repository, err := runtimebinding.NewSQLRepository(host.Database(), host.Profile(), host.Renderer())
	if err != nil {
		return err
	}
	if err := repository.Prepare(startupContext, migrations); err != nil {
		return err
	}
	artifactDirectory := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_ARTIFACT_DIR"))
	if artifactDirectory == "" {
		if !identityConfig.Development || databaseConfig.Driver != "sqlite" {
			return errors.New("PRAXIS_CONTROL_ARTIFACT_DIR is required")
		}
		artifactDirectory = filepath.Join(filepath.Dir(databaseConfig.SQLitePath), "artifacts")
	}
	if !filepath.IsAbs(artifactDirectory) {
		absolute, err := filepath.Abs(artifactDirectory)
		if err != nil {
			return err
		}
		artifactDirectory = absolute
	}
	artifactObjects, err := artifactstore.Open(artifactDirectory)
	if err != nil {
		return err
	}

	identity, err := identityclient.Open(startupContext, identityConfig)
	if err != nil {
		return err
	}
	defer identity.Close(context.Background())
	if err := identity.ReconcilePermissions(startupContext, runtimehttp.PermissionSourceOwner(), runtimehttp.PermissionDefinitions()); err != nil {
		return err
	}
	runtimeIdentity, err := runtimeidentityclient.Open(runtimeIdentityConfig)
	if err != nil {
		return err
	}
	servicePrincipalVerifier, err := serviceprincipal.Open(servicePrincipalConfig)
	if err != nil {
		return err
	}
	var runtimeReconciler *runtimehandlers.RuntimeReconciler
	var runtimeDriver runtimehandlers.RuntimeDriver
	if runtimeConfig.RuntimeDriver() == domain.DriverKubernetes || runtimeConfig.RuntimeDriver() == domain.DriverLocalDocker {
		accessSecrets, secretErr := runtimecomposition.OpenRuntimeAccessSecretsFromEnvironment()
		if secretErr != nil {
			return secretErr
		}
		defer accessSecrets.Close()
		bootstrapIssuer, bootstrapErr := runtimecomposition.NewBootstrapIssuer(runtimeIdentity, accessSecrets)
		if bootstrapErr != nil {
			return bootstrapErr
		}
		connectionBinder, bindingErr := runtimecomposition.NewDirectConnectionBinder(connectionRegistry, accessSecrets)
		if bindingErr != nil {
			return bindingErr
		}
		switch runtimeConfig.RuntimeDriver() {
		case domain.DriverKubernetes:
			kubernetesConfig, configErr := kubernetesdriver.ConfigFromEnvironment(runtimeConfig.SecurityProfileRevision, runtimeConfig.NetworkPolicyRevision)
			if configErr != nil {
				return configErr
			}
			runtimeDriver, err = kubernetesdriver.OpenInCluster(kubernetesConfig)
		case domain.DriverLocalDocker:
			localConfig, configErr := localdockerdriver.ConfigFromEnvironment(runtimeConfig.SecurityProfileRevision, runtimeConfig.NetworkPolicyRevision)
			if configErr != nil {
				return configErr
			}
			runtimeDriver, err = localdockerdriver.Open(startupContext, localConfig)
		}
		if err != nil {
			return err
		}
		runtimeReconciler, err = runtimehandlers.NewRuntimeReconciler(
			repository, repository, bootstrapIssuer, runtimeDriver, connectionBinder, runtimeConfig.RuntimeDriver(),
		)
		if err != nil {
			return err
		}
	}
	idleReconciler, err := runtimehandlers.NewRuntimeIdleReconciler(repository, connectionRegistry, runtimeDriver, runtimeConfig.RuntimeDriver())
	if err != nil {
		return err
	}
	nodeRegistration, err := noderegistry.Open(nodeRegistryConfig)
	if err != nil {
		return err
	}
	commandSigner, err := controlcommands.Open(commandSigningConfig)
	if err != nil {
		return err
	}
	defer commandSigner.Close()
	relay, err := relayconnections.Open(relayConfig, connectionRegistry, repository, runtimeIdentity)
	if err != nil {
		return err
	}
	origins := splitOrigins(os.Getenv("PRAXIS_CONTROL_MANAGEMENT_ALLOWED_ORIGINS"))
	snapshotApplication, err := runtimehandlers.NewSnapshotApplication(repository, connectionRegistry)
	if err != nil {
		return err
	}
	management, err := runtimehttp.NewManagementHandler(runtimehttp.Config{
		AllowedOrigins: origins,
		Development:    identityConfig.Development,
		Snapshots:      snapshotApplication,
	}, identity.Authenticator(), identity.Authorization(), repository, repository, repository)
	if err != nil {
		return err
	}
	artifactUploads, err := artifactupload.NewRoutes(repository, artifactObjects, nil)
	if err != nil {
		return err
	}
	nodes, err := runtimehttp.NewNodeHandler(nodeRegistration, repository, runtimeIdentity, connectionRegistry, relay, commandSigner, nil)
	if err != nil {
		return err
	}
	conversations, err := conversationhttp.NewHandler(conversationhttp.Config{}, identity.Authenticator(), repository, connectionRegistry, guard, relay)
	if err != nil {
		return err
	}
	workspaceApplication, err := runtimehandlers.NewWorkspaceApplication(repository, runtimeConfig, connectionRegistry)
	if err != nil {
		return err
	}
	workspaceAPI, err := runtimehttp.NewWorkspaceHandler(runtimehttp.Config{
		AllowedOrigins: origins,
		Development:    identityConfig.Development,
	}, identity.Authenticator(), workspaceApplication)
	if err != nil {
		return err
	}
	workspaceResolution, err := runtimehttp.NewWorkspaceResolutionHandler(servicePrincipalVerifier, repository)
	if err != nil {
		return err
	}
	repositoryResolution, err := runtimehttp.NewRepositoryResolutionHandler(servicePrincipalVerifier, repository)
	if err != nil {
		return err
	}
	coding := http.NewServeMux()
	coding.Handle(runtimehttp.CodeBasePath+"/config", workspaceAPI)
	coding.Handle(runtimehttp.CodeBasePath+"/nodes", workspaceAPI)
	coding.Handle(runtimehttp.CodeBasePath+"/workspaces/command", workspaceAPI)
	coding.Handle(conversationhttp.BasePath+"/", conversations)
	frontend, err := frontendmodule.NewRoutes()
	if err != nil {
		return err
	}
	browserGateway, err := identity.BrowserGateway(identitybrowser.Config{
		AllowGlobalApplication: true,
		ApplicationKey:         identitysdk.ApplicationKey(identityclient.Audience),
		Cookie: identitybrowser.CookieConfig{
			Name: "praxis_control_identity_refresh", Path: browseridentity.BasePath, Secure: !identityConfig.Development, SameSite: http.SameSiteLaxMode,
		},
	})
	if err != nil {
		return err
	}
	browserAuth, err := browseridentity.NewRoutes(browserGateway)
	if err != nil {
		return err
	}
	application, err := httpservice.NewRouter(management, nodes, coding, frontend, browserAuth)
	if err != nil {
		return err
	}

	root := http.NewServeMux()
	root.Handle("GET /live", healthHandler(nil))
	root.Handle("GET /ready", healthHandler(host.Database().PingContext))
	root.Handle("POST "+runtimehttp.WorkspaceResolutionPath, workspaceResolution)
	root.Handle("POST "+runtimehttp.RepositoryResolutionPath, repositoryResolution)
	root.Handle(artifactupload.BasePath+"/", artifactUploads)
	root.Handle("/", application)
	server := &http.Server{
		Addr:              net.JoinHostPort(environment("PRAXIS_CONTROL_BIND_HOST", "0.0.0.0"), servicePort),
		Handler:           root,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
		TLSConfig:         transportTLS,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go reconcileWorkspaces(shutdownContext, workspaceApplication)
	if runtimeReconciler != nil {
		go reconcileRuntimes(shutdownContext, runtimeReconciler)
	}
	go reconcileIdleRuntimes(shutdownContext, idleReconciler)
	go func() {
		<-shutdownContext.Done()
		context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(context)
	}()

	slog.Info("praxis-control listening", "address", server.Addr, "tls", transportTLS != nil)
	var serveErr error
	if transportTLS == nil {
		serveErr = server.ListenAndServe()
	} else {
		serveErr = server.ListenAndServeTLS("", "")
	}
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return nil
}

func controlTLSConfig(development bool) (*tls.Config, error) {
	certificateFile := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_TLS_CERT_FILE"))
	privateKeyFile := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_TLS_KEY_FILE"))
	if certificateFile == "" && privateKeyFile == "" {
		if development {
			return nil, nil
		}
		return nil, errors.New("PRAXIS_CONTROL_TLS_CERT_FILE and PRAXIS_CONTROL_TLS_KEY_FILE are required")
	}
	if certificateFile == "" || privateKeyFile == "" || !filepath.IsAbs(certificateFile) || !filepath.IsAbs(privateKeyFile) {
		return nil, errors.New("Control TLS certificate and private key paths must both be absolute")
	}
	for path, private := range map[string]bool{certificateFile: false, privateKeyFile: true} {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("Control TLS material is unsafe")
		}
		if private && info.Mode().Perm()&0o007 != 0 {
			return nil, errors.New("Control TLS private key is accessible to another account")
		}
	}
	certificate, err := tls.LoadX509KeyPair(certificateFile, privateKeyFile)
	if err != nil {
		return nil, errors.New("Control TLS certificate and private key are invalid")
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{certificate},
	}, nil
}

func reconcileIdleRuntimes(ctx context.Context, reconciler *runtimehandlers.RuntimeIdleReconciler) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		reconcileContext, cancel := context.WithTimeout(ctx, 2*time.Minute)
		_ = reconciler.Reconcile(reconcileContext, time.Now().UTC())
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func reconcileWorkspaces(ctx context.Context, application *runtimehandlers.WorkspaceApplication) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		reconcileContext, cancel := context.WithTimeout(ctx, 20*time.Second)
		_ = application.Reconcile(reconcileContext, time.Now().UTC())
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func reconcileRuntimes(ctx context.Context, reconciler *runtimehandlers.RuntimeReconciler) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		reconcileContext, cancel := context.WithTimeout(ctx, 2*time.Minute)
		_ = reconciler.Reconcile(reconcileContext, time.Now().UTC())
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func healthHandler(check func(context.Context) error) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		response.Header().Set("Referrer-Policy", "no-referrer")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		if check != nil {
			context, cancel := context.WithTimeout(request.Context(), time.Second)
			defer cancel()
			if err := check(context); err != nil {
				http.Error(response, "unavailable", http.StatusServiceUnavailable)
				return
			}
		}
		response.WriteHeader(http.StatusNoContent)
	})
}

func splitOrigins(value string) []string {
	values := strings.Split(value, ",")
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result = append(result, value)
		}
	}
	return result
}

func environment(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
