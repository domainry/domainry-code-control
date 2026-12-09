package guardclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	identity "github.com/domainry/praxis-identity/serviceidentity"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const (
	guardAudience       = "praxis-llm-guard"
	admissionContract   = "conversation-message-admission-v1"
	maximumResponseSize = 256 << 10
)

var (
	ErrRejected     = errors.New("conversation message was rejected")
	ErrUnavailable  = errors.New("Guard is unavailable")
	carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")
)

type Config struct {
	Endpoint                string
	IdentityEndpoint        string
	WorkloadKeyID           string
	WorkloadPrivateKeyFile  string
	Development             bool
	DevelopmentGuardHost    string
	DevelopmentIdentityHost string
}

func ConfigFromEnvironment(development bool) (Config, error) {
	config := Config{
		Endpoint:                strings.TrimSpace(os.Getenv("PRAXIS_LLM_GUARD_ENDPOINT")),
		IdentityEndpoint:        strings.TrimSpace(os.Getenv("IDENTITY_ENDPOINT")),
		WorkloadKeyID:           strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_WORKLOAD_KEY_ID")),
		WorkloadPrivateKeyFile:  strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_WORKLOAD_PRIVATE_KEY_FILE")),
		Development:             development,
		DevelopmentGuardHost:    strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_DEVELOPMENT_GUARD_HOST")),
		DevelopmentIdentityHost: strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_DEVELOPMENT_IDENTITY_HOST")),
	}
	if config.Endpoint == "" || config.IdentityEndpoint == "" || config.WorkloadKeyID == "" || config.WorkloadPrivateKeyFile == "" {
		return Config{}, errors.New("Control Guard adapter configuration is required")
	}
	return config, nil
}

type Client struct {
	endpoint *url.URL
	http     *http.Client
	identity *identity.Client
}

func Open(config Config) (*Client, error) {
	endpoint, developmentHost, err := validateEndpoint(config.Endpoint, config.Development, config.DevelopmentGuardHost)
	if err != nil {
		return nil, err
	}
	httpClient, err := hardenedHTTPClient(endpoint, config.Development, developmentHost)
	if err != nil {
		return nil, err
	}
	workload, err := identity.NewClient(identity.ClientConfig{
		Endpoint: config.IdentityEndpoint, ApplicationKey: "praxis-control", KeyID: config.WorkloadKeyID,
		PrivateKeyFile: config.WorkloadPrivateKeyFile, Development: config.Development,
		DevelopmentHost: config.DevelopmentIdentityHost,
	})
	if err != nil {
		return nil, err
	}
	return &Client{endpoint: endpoint, http: httpClient, identity: workload}, nil
}

type Attachment struct {
	ID        string `json:"id"`
	MediaType string `json:"media_type"`
	SHA256    string `json:"sha256,omitempty"`
	Text      string `json:"text,omitempty"`
}

type EvaluateRequest struct {
	IdempotencyKey       string
	WorkspaceID          string
	SessionID            string
	ConversationRevision string
	MessageID            string
	MessageUse           string
	RunID                string
	Content              string
	Attachments          []Attachment
}

type EvaluateResponse struct {
	ContractVersion        string   `json:"contract_version"`
	DecisionID             string   `json:"decision_id"`
	FindingID              string   `json:"finding_id,omitempty"`
	Verdict                string   `json:"verdict"`
	RiskLevel              string   `json:"risk_level"`
	ReasonCodes            []string `json:"reason_codes"`
	AllowedActions         []string `json:"allowed_actions"`
	MessageDigest          string   `json:"message_digest"`
	CanonicalMessageDigest string   `json:"canonical_message_digest"`
	AttachmentDigest       string   `json:"attachment_digest"`
	ContextDigest          string   `json:"context_digest"`
	PolicyRevision         string   `json:"policy_revision"`
	DetectorRelease        string   `json:"detector_release"`
	AdmissionToken         string   `json:"admission_token"`
	DecidedAt              int64    `json:"decided_at"`
	ExpiresAt              int64    `json:"expires_at"`
}

func (value EvaluateResponse) String() string {
	return fmt.Sprintf("EvaluateResponse{decision_id:%q, verdict:%q, risk_level:%q, admission_token:[redacted]}", value.DecisionID, value.Verdict, value.RiskLevel)
}

func (value EvaluateResponse) GoString() string { return value.String() }

type evaluateWireRequest struct {
	ContractVersion      string       `json:"contract_version"`
	IdempotencyKey       string       `json:"idempotency_key"`
	Source               string       `json:"source"`
	WorkspaceID          string       `json:"workspace_id"`
	SessionID            string       `json:"session_id"`
	ConversationRevision string       `json:"conversation_revision"`
	MessageID            string       `json:"message_id"`
	MessageUse           string       `json:"message_use"`
	RunID                string       `json:"run_id"`
	Content              string       `json:"content"`
	Attachments          []Attachment `json:"attachments,omitempty"`
}

func (client *Client) Evaluate(ctx context.Context, tenantID, subjectToken string, input EvaluateRequest) (EvaluateResponse, error) {
	if client == nil || client.identity == nil || ctx == nil || !validBearer(subjectToken) || !validIdentifier(tenantID) || validateEvaluate(input) != nil {
		return EvaluateResponse{}, ErrUnavailable
	}
	serviceToken, err := client.identity.Token(ctx, tenantID, guardAudience, []identity.Grant{{Resource: "guard_message", Action: "evaluate_desktop"}})
	if err != nil {
		return EvaluateResponse{}, ErrUnavailable
	}
	wire := evaluateWireRequest{
		ContractVersion: admissionContract, IdempotencyKey: input.IdempotencyKey, Source: "desktop",
		WorkspaceID: input.WorkspaceID, SessionID: input.SessionID, ConversationRevision: input.ConversationRevision,
		MessageID: input.MessageID, MessageUse: input.MessageUse, RunID: input.RunID, Content: input.Content, Attachments: input.Attachments,
	}
	var output EvaluateResponse
	status, err := client.request(ctx, http.MethodPost, "/v1/conversation-messages/evaluate", serviceToken.Bearer(), subjectToken, wire, &output)
	if err != nil {
		if status == http.StatusBadRequest || status == http.StatusForbidden || status == http.StatusUnprocessableEntity {
			return EvaluateResponse{}, ErrRejected
		}
		return EvaluateResponse{}, ErrUnavailable
	}
	if output.ContractVersion != admissionContract || !validIdentifier(output.DecisionID) || output.Verdict != "allow" ||
		output.AdmissionToken == "" || len(output.AdmissionToken) > 16<<10 || output.AdmissionToken != strings.TrimSpace(output.AdmissionToken) ||
		output.CanonicalMessageDigest == "" || output.ExpiresAt <= time.Now().UTC().UnixMilli() {
		clearString(&output.AdmissionToken)
		if output.Verdict != "allow" {
			return EvaluateResponse{}, ErrRejected
		}
		return EvaluateResponse{}, ErrUnavailable
	}
	return output, nil
}

type consumeRequest struct {
	AdmissionToken string `json:"admission_token"`
	ConsumptionID  string `json:"consumption_id"`
}

type Consumption struct {
	DecisionID    string `json:"decision_id"`
	Nonce         string `json:"nonce"`
	ConsumptionID string `json:"consumption_id"`
	ConsumedAt    int64  `json:"consumed_at"`
}

func (client *Client) Consume(ctx context.Context, tenantID, admissionToken, consumptionID string) error {
	if client == nil || client.identity == nil || ctx == nil || !validIdentifier(tenantID) || !validIdentifier(consumptionID) ||
		admissionToken == "" || len(admissionToken) > 16<<10 || admissionToken != strings.TrimSpace(admissionToken) {
		return ErrUnavailable
	}
	serviceToken, err := client.identity.Token(ctx, tenantID, guardAudience, []identity.Grant{{Resource: "guard_admission", Action: "consume"}})
	if err != nil {
		return ErrUnavailable
	}
	input := consumeRequest{AdmissionToken: admissionToken, ConsumptionID: consumptionID}
	var output Consumption
	status, err := client.request(ctx, http.MethodPost, "/v1/admissions/consume", serviceToken.Bearer(), "", input, &output)
	clearString(&input.AdmissionToken)
	if err != nil || status != http.StatusOK || output.ConsumptionID != consumptionID || !validIdentifier(output.DecisionID) || !validIdentifier(output.Nonce) || output.ConsumedAt <= 0 {
		return ErrUnavailable
	}
	return nil
}

func (client *Client) request(ctx context.Context, method, path, bearer, subject string, input, output any) (int, error) {
	body, err := json.Marshal(input)
	if err != nil || len(body) > 6<<20 {
		clear(body)
		return 0, ErrUnavailable
	}
	defer clear(body)
	endpoint := *client.endpoint
	endpoint.Path = path
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return 0, ErrUnavailable
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+bearer)
	if subject != "" {
		request.Header.Set("X-Praxis-Subject-Token", subject)
	}
	response, err := client.http.Do(request)
	if err != nil {
		return 0, ErrUnavailable
	}
	defer response.Body.Close()
	status := response.StatusCode
	mediaType, parameters, mediaErr := mime.ParseMediaType(strings.TrimSpace(response.Header.Get("Content-Type")))
	if response.ContentLength > maximumResponseSize || response.Header.Get("Content-Encoding") != "" || mediaErr != nil || mediaType != "application/json" || len(parameters) != 0 {
		_, _ = io.CopyN(io.Discard, response.Body, 4096)
		return status, ErrUnavailable
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maximumResponseSize+1))
	if err != nil || len(content) == 0 || len(content) > maximumResponseSize {
		clear(content)
		return status, ErrUnavailable
	}
	defer clear(content)
	if status < 200 || status >= 300 {
		return status, ErrUnavailable
	}
	if err := protocol.DecodeStrict(content, output); err != nil {
		return status, ErrUnavailable
	}
	return status, nil
}

func validateEvaluate(value EvaluateRequest) error {
	if !validIdentifier(value.IdempotencyKey) || !validIdentifier(value.WorkspaceID) || !validIdentifier(value.SessionID) ||
		!validIdentifier(value.MessageID) || !validIdentifier(value.RunID) || value.ConversationRevision == "" || len(value.ConversationRevision) > 128 ||
		(value.MessageUse != "prompt" && value.MessageUse != "steer") || strings.TrimSpace(value.Content) == "" || len(value.Content) > 1<<20 || len(value.Attachments) > 16 {
		return errors.New("Guard evaluation is invalid")
	}
	return nil
}

func validateEndpoint(raw string, development bool, configuredDevelopmentHost string) (*url.URL, string, error) {
	developmentHost := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(configuredDevelopmentHost), "."))
	if developmentHost != "" && (!development || !validDNSName(developmentHost)) {
		return nil, "", errors.New("Control Guard development host is invalid")
	}
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.RawPath != "" || (endpoint.Path != "" && endpoint.Path != "/") {
		return nil, "", errors.New("Control Guard endpoint is invalid")
	}
	host := strings.ToLower(strings.TrimSuffix(endpoint.Hostname(), "."))
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	scheme := strings.ToLower(endpoint.Scheme)
	if scheme != "https" && !(development && scheme == "http" && (loopback || host == developmentHost)) {
		return nil, "", errors.New("Control Guard endpoint must use HTTPS")
	}
	port := endpoint.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	parsedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil || parsedPort == 0 || host == "" {
		return nil, "", errors.New("Control Guard endpoint is invalid")
	}
	if address, err := netip.ParseAddr(host); err == nil && !allowedAddress(address.Unmap(), development, host, developmentHost) {
		return nil, "", errors.New("Control Guard endpoint address is forbidden")
	}
	endpoint.Scheme, endpoint.Host, endpoint.Path = scheme, net.JoinHostPort(host, port), ""
	return endpoint, developmentHost, nil
}

func hardenedHTTPClient(endpoint *url.URL, development bool, developmentHost string) (*http.Client, error) {
	host, port := endpoint.Hostname(), endpoint.Port()
	dialer := &net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}
	dialContext := func(ctx context.Context, network, address string) (net.Conn, error) {
		addressHost, addressPort, err := net.SplitHostPort(address)
		if err != nil || (network != "tcp" && network != "tcp4" && network != "tcp6") || !strings.EqualFold(strings.TrimSuffix(addressHost, "."), host) || addressPort != port {
			return nil, ErrUnavailable
		}
		addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil || len(addresses) == 0 {
			return nil, ErrUnavailable
		}
		for _, address := range addresses {
			address = address.Unmap()
			if !allowedAddress(address, development, host, developmentHost) {
				return nil, ErrUnavailable
			}
			connection, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
			if err == nil {
				return connection, nil
			}
		}
		return nil, ErrUnavailable
	}
	transport := &http.Transport{
		Proxy: nil, DialContext: dialContext, DisableCompression: true, ForceAttemptHTTP2: true,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, ServerName: host},
		MaxIdleConns:    16, MaxIdleConnsPerHost: 8, IdleConnTimeout: 30 * time.Second,
	}
	return &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

func allowedAddress(address netip.Addr, development bool, host, developmentHost string) bool {
	if !address.IsValid() || address.IsUnspecified() || address.IsMulticast() || address.IsLinkLocalUnicast() || address.IsLinkLocalMulticast() || carrierGradeNAT.Contains(address) {
		return false
	}
	if address.IsLoopback() {
		return development && (host == "localhost" || host == "127.0.0.1" || host == "::1" || host == developmentHost)
	}
	return true
}

func validBearer(value string) bool {
	return value != "" && len(value) <= 16<<10 && value == strings.TrimSpace(value) && !strings.ContainsAny(value, " \t\r\n")
}

func validIdentifier(value string) bool {
	if value == "" || len(value) > 200 || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range value {
		if character != '-' && character != '_' && character != '.' && character != ':' &&
			(character < 'a' || character > 'z') && (character < 'A' || character > 'Z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func validDNSName(value string) bool {
	if value == "" || len(value) > 253 || strings.Contains(value, "..") {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
	}
	return true
}

func clearString(value *string) {
	if value == nil {
		return
	}
	bytes := []byte(*value)
	clear(bytes)
	*value = ""
}
