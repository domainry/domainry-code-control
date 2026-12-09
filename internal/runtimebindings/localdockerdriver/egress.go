package localdockerdriver

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	egressBrokerContainer = "praxis-control-local-egress"
	egressBrokerAlias     = "praxis-egress"
	egressOutboundNetwork = "praxis-control-local-egress-outbound"
	egressProxyURL        = "http://praxis-egress:32100"
)

type policyStore struct {
	path         string
	destinations []string
}

type policyDocument struct {
	Version  uint32                  `json:"version"`
	Runtimes []runtimePolicyDocument `json:"runtimes"`
}

type runtimePolicyDocument struct {
	RuntimeID            string                `json:"runtimeId"`
	SourceIPs            []string              `json:"sourceIps"`
	IssuedAtUnixMillis   int64                 `json:"issuedAtUnixMillis"`
	ExpiresAtUnixMillis  int64                 `json:"expiresAtUnixMillis"`
	MaxTunnelSeconds     uint64                `json:"maxTunnelSeconds"`
	MaxTunnelBytes       uint64                `json:"maxTunnelBytes"`
	MaxConcurrentTunnels uint32                `json:"maxConcurrentTunnels"`
	Destinations         []destinationDocument `json:"destinations"`
}

type destinationDocument struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
}

type egressGrant struct {
	runtimeScope string
	sourceIP     string
}

func openPolicyStore(dataDirectory string, destinations []string) (*policyStore, error) {
	directory := filepath.Join(dataDirectory, "egress")
	if err := preparePrivateDirectory(directory); err != nil {
		return nil, err
	}
	values := append([]string(nil), destinations...)
	sort.Strings(values)
	store := &policyStore{path: filepath.Join(directory, "policy.json"), destinations: values}
	if err := store.replace(nil, time.Now().UTC()); err != nil {
		return nil, err
	}
	return store, nil
}

func preparePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return errors.New("Local Docker data directory is unavailable")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("Local Docker data directory is invalid")
	}
	if err := os.Chmod(path, 0o700); err != nil {
		return errors.New("Local Docker data directory permissions are invalid")
	}
	return nil
}

func (store *policyStore) replace(grants []egressGrant, now time.Time) error {
	if store == nil || now.IsZero() || len(grants) > 4096 {
		return errors.New("Local Docker egress policy is invalid")
	}
	destinations := make([]destinationDocument, 0, len(store.destinations))
	for _, host := range store.destinations {
		destinations = append(destinations, destinationDocument{Host: host, Port: 443})
	}
	sort.Slice(grants, func(left, right int) bool { return grants[left].runtimeScope < grants[right].runtimeScope })
	document := policyDocument{Version: 1, Runtimes: make([]runtimePolicyDocument, 0, len(grants))}
	for _, grant := range grants {
		if grant.runtimeScope == "" || netIP(grant.sourceIP) == "" {
			return errors.New("Local Docker egress grant is invalid")
		}
		document.Runtimes = append(document.Runtimes, runtimePolicyDocument{
			RuntimeID: grant.runtimeScope, SourceIPs: []string{grant.sourceIP}, IssuedAtUnixMillis: now.UnixMilli(),
			ExpiresAtUnixMillis: now.Add(10 * time.Minute).UnixMilli(), MaxTunnelSeconds: 300,
			MaxTunnelBytes: 256 << 20, MaxConcurrentTunnels: 64, Destinations: destinations,
		})
	}
	payload, err := json.Marshal(document)
	if err != nil || len(payload) > 1<<20 {
		return errors.New("Local Docker egress policy serialization failed")
	}
	temporary, err := os.CreateTemp(filepath.Dir(store.path), ".policy-*")
	if err != nil {
		return errors.New("Local Docker egress policy is unavailable")
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return errors.New("Local Docker egress policy permissions are invalid")
	}
	if _, err := temporary.Write(payload); err != nil {
		temporary.Close()
		return errors.New("Local Docker egress policy write failed")
	}
	clear(payload)
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return errors.New("Local Docker egress policy sync failed")
	}
	if err := temporary.Close(); err != nil {
		return errors.New("Local Docker egress policy close failed")
	}
	if err := os.Rename(temporaryPath, store.path); err != nil {
		return errors.New("Local Docker egress policy replace failed")
	}
	return nil
}

func (store *policyStore) mount() string {
	return fmt.Sprintf("type=bind,src=%s,dst=/run/praxis-egress,readonly", filepath.Dir(store.path))
}
