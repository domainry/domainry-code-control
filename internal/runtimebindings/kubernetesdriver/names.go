package kubernetesdriver

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

const (
	labelComponent       = "app.kubernetes.io/component"
	labelInstance        = "app.kubernetes.io/instance"
	labelManagedBy       = "app.kubernetes.io/managed-by"
	labelName            = "app.kubernetes.io/name"
	labelOwnerScope      = "praxis.io/owner-scope"
	labelRuntimeScope    = "praxis.io/runtime-scope"
	annotationSpecDigest = "praxis.io/spec-digest"
	annotationImage      = "praxis.io/image-digest"
	annotationSecurity   = "praxis.io/security-profile-revision"
	annotationNetwork    = "praxis.io/network-policy-revision"
	annotationFencing    = "praxis.io/fencing-revision"
)

type resourceNames struct {
	instance      string
	pod           string
	service       string
	networkPolicy string
	ownerVolume   string
	ownerScope    string
	runtimeScope  string
}

func namesFor(identity domain.Identity) (resourceNames, error) {
	if identity.Validate() != nil {
		return resourceNames{}, domain.ErrInvalid
	}
	ownerScope := scopeHash(identity.TenantID, string(identity.OwnerKey))
	runtimeScope := scopeHash(identity.TenantID, string(identity.OwnerKey), string(identity.RuntimeID))
	return resourceNames{
		instance:      "prx-" + runtimeScope[:32],
		pod:           "prx-runtime-" + runtimeScope[:32],
		service:       "prx-runtime-" + runtimeScope[:32],
		networkPolicy: "prx-runtime-" + runtimeScope[:32],
		ownerVolume:   "prx-owner-" + ownerScope[:32],
		ownerScope:    ownerScope,
		runtimeScope:  runtimeScope,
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

func runtimeLabels(names resourceNames) map[string]string {
	return map[string]string{
		labelName:         "praxis-runtime",
		labelComponent:    "coding-runtime",
		labelInstance:     names.instance,
		labelManagedBy:    "praxis-control",
		labelOwnerScope:   names.ownerScope,
		labelRuntimeScope: names.runtimeScope,
	}
}

func runtimeAnnotations(spec domain.RuntimeSpec) (map[string]string, error) {
	digest, err := spec.Digest()
	if err != nil {
		return nil, err
	}
	return map[string]string{
		annotationSpecDigest: digest,
		annotationImage:      spec.Image.Digest,
		annotationSecurity:   spec.SecurityProfileRevision,
		annotationNetwork:    spec.NetworkPolicyRevision,
		annotationFencing:    strconv.FormatUint(spec.FencingRevision, 10),
	}, nil
}
