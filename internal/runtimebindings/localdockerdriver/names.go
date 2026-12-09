package localdockerdriver

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type resourceNames struct {
	container    string
	network      string
	ownerVolume  string
	ownerScope   string
	runtimeScope string
}

func namesFor(identity domain.Identity) (resourceNames, error) {
	if identity.Validate() != nil {
		return resourceNames{}, domain.ErrInvalid
	}
	ownerScope := scopeHash(identity.TenantID, string(identity.OwnerKey))
	runtimeScope := scopeHash(identity.TenantID, string(identity.OwnerKey), string(identity.RuntimeID))
	return resourceNames{
		container:    "prx-local-runtime-" + runtimeScope[:24],
		network:      "prx-local-network-" + runtimeScope[:24],
		ownerVolume:  "prx-local-owner-" + ownerScope[:24],
		ownerScope:   ownerScope,
		runtimeScope: runtimeScope,
	}, nil
}

func scopeHash(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		hash.Write([]byte(strconv.Itoa(len(part))))
		hash.Write([]byte{':'})
		hash.Write([]byte(part))
		hash.Write([]byte{'\n'})
	}
	return hex.EncodeToString(hash.Sum(nil))
}
