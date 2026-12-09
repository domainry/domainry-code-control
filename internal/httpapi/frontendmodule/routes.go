package frontendmodule

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	ModuleBasePath = "/praxis/modules/praxis-control/0.1.0"
	manifestPath   = ModuleBasePath + "/module.json"
	assetName      = "praxis-control-module.v0.1.0.js"
	assetPath      = ModuleBasePath + "/" + assetName
)

//go:embed assets/module.json assets/praxis-control-module.v0.1.0.js
var distribution embed.FS

type descriptor struct {
	Schema                string            `json:"schema"`
	ModuleKey             string            `json:"module_key"`
	OwnerService          string            `json:"owner_service"`
	Version               string            `json:"version"`
	ShellContractVersion  string            `json:"shell_contract_version"`
	FrontendEntry         string            `json:"frontend_entry"`
	ContentDigestSHA256   string            `json:"content_digest_sha256"`
	Integrity             string            `json:"integrity"`
	Routes                []descriptorRoute `json:"routes"`
	Navigation            []navigationItem  `json:"navigation"`
	APIBindings           []apiBinding      `json:"api_bindings"`
	Locales               []string          `json:"locales"`
	MinimumConsoleVersion string            `json:"minimum_console_version"`
}

type descriptorRoute struct {
	Path                 string   `json:"path"`
	Export               string   `json:"export"`
	RequiredCapabilities []string `json:"required_capabilities"`
}

type navigationItem struct {
	Group                string            `json:"group"`
	Key                  string            `json:"key"`
	Route                string            `json:"route"`
	Icon                 string            `json:"icon"`
	Labels               map[string]string `json:"labels"`
	RequiredCapabilities []string          `json:"required_capabilities"`
}

type apiBinding struct {
	Audience           string   `json:"audience"`
	PathPrefixes       []string `json:"path_prefixes"`
	Methods            []string `json:"methods"`
	BrowserSessionPath string   `json:"browser_session_path"`
}

type routes struct {
	manifest []byte
	asset    []byte
	etag     string
}

func NewRoutes() (http.Handler, error) {
	manifest, err := distribution.ReadFile("assets/module.json")
	if err != nil {
		return nil, errors.New("read embedded Praxis Control frontend descriptor")
	}
	asset, err := distribution.ReadFile("assets/" + assetName)
	if err != nil {
		return nil, errors.New("read embedded Praxis Control frontend module")
	}
	return newRoutes(manifest, asset)
}

func newRoutes(manifest, asset []byte) (http.Handler, error) {
	if len(manifest) == 0 || len(manifest) > 32<<10 || len(asset) == 0 || len(asset) > 4<<20 {
		return nil, errors.New("Praxis Control frontend distribution size is invalid")
	}
	decoder := json.NewDecoder(bytes.NewReader(manifest))
	decoder.DisallowUnknownFields()
	var value descriptor
	if err := decoder.Decode(&value); err != nil {
		return nil, errors.New("decode Praxis Control frontend descriptor")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("Praxis Control frontend descriptor has trailing JSON")
	}
	if err := validateDescriptor(value, asset); err != nil {
		return nil, err
	}
	return &routes{manifest: bytes.Clone(manifest), asset: bytes.Clone(asset), etag: `"sha256-` + value.ContentDigestSHA256 + `"`}, nil
}

func validateDescriptor(value descriptor, asset []byte) error {
	capabilities := []string{"code.control_resources.read"}
	if value.Schema != "praxis-console-source-module-v1" || value.ModuleKey != "praxis-control" || value.OwnerService != "praxis-control" ||
		value.Version != "0.1.0" || value.ShellContractVersion != "praxis-console-shell-v1" || value.FrontendEntry != assetPath ||
		value.MinimumConsoleVersion != "0.1.0" || len(value.Routes) != 1 ||
		!exactRoute(value.Routes[0], "/code/resources", "mountPraxisControlResourcesModule", capabilities) ||
		len(value.Navigation) != 1 || !exactNavigation(value.Navigation[0], capabilities) ||
		len(value.APIBindings) != 1 || value.APIBindings[0].Audience != "praxis-control" ||
		!exactStrings(value.APIBindings[0].PathPrefixes, []string{"/api/control-management/v1/"}) ||
		!exactStrings(value.APIBindings[0].Methods, []string{"GET"}) || value.APIBindings[0].BrowserSessionPath != "/api/code/v1/auth" ||
		!exactStrings(value.Locales, []string{"en-US", "zh-CN", "ja-JP"}) {
		return errors.New("Praxis Control frontend descriptor contract is invalid")
	}
	digest := sha256.Sum256(asset)
	declaredDigest, err := hex.DecodeString(value.ContentDigestSHA256)
	if err != nil || len(declaredDigest) != sha256.Size || subtle.ConstantTimeCompare(declaredDigest, digest[:]) != 1 {
		return errors.New("Praxis Control frontend digest does not match embedded module")
	}
	if !strings.HasPrefix(value.Integrity, "sha256-") {
		return errors.New("Praxis Control frontend integrity is invalid")
	}
	declaredIntegrity, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value.Integrity, "sha256-"))
	if err != nil || len(declaredIntegrity) != sha256.Size || subtle.ConstantTimeCompare(declaredIntegrity, digest[:]) != 1 {
		return errors.New("Praxis Control frontend integrity does not match embedded module")
	}
	return nil
}

func exactRoute(actual descriptorRoute, path, export string, capabilities []string) bool {
	return actual.Path == path && actual.Export == export && exactStrings(actual.RequiredCapabilities, capabilities)
}

func exactNavigation(actual navigationItem, capabilities []string) bool {
	labels := map[string]string{"en-US": "Resources", "zh-CN": "资源", "ja-JP": "リソース"}
	if actual.Group != "development" || actual.Key != "control-resources" || actual.Route != "/code/resources" || actual.Icon != "server" ||
		!exactStrings(actual.RequiredCapabilities, capabilities) || len(actual.Labels) != len(labels) {
		return false
	}
	for locale, label := range labels {
		if actual.Labels[locale] != label {
			return false
		}
	}
	return true
}

func exactStrings(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for index := range expected {
		if actual[index] != expected[index] {
			return false
		}
	}
	return true
}

func (handler *routes) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(response.Header())
	if request == nil || request.URL == nil || request.URL.RawQuery != "" || request.URL.Fragment != "" {
		http.Error(response, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		response.Header().Set("Allow", "GET, HEAD")
		http.Error(response, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	switch request.URL.Path {
	case manifestPath:
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("Content-Type", "application/json")
		handler.write(response, request, handler.manifest)
	case assetPath:
		response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		response.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		response.Header().Set("ETag", handler.etag)
		if request.Header.Get("If-None-Match") == handler.etag {
			response.WriteHeader(http.StatusNotModified)
			return
		}
		handler.write(response, request, handler.asset)
	default:
		http.NotFound(response, request)
	}
}

func (handler *routes) write(response http.ResponseWriter, request *http.Request, content []byte) {
	response.Header().Set("Content-Length", strconv.Itoa(len(content)))
	response.WriteHeader(http.StatusOK)
	if request.Method == http.MethodHead {
		return
	}
	_, _ = response.Write(content)
}

func setSecurityHeaders(header http.Header) {
	header.Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
	header.Set("X-Robots-Tag", "noindex, nofollow")
}
