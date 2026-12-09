package conversation

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/domainry/praxis-control/internal/composition/guardclient"
	protocol "github.com/domainry/praxis-protocol/go/v5"
)

const (
	maximumContentBlocks         = 256
	maximumAttachments           = 16
	maximumAttachmentTextBytes   = 256 << 10
	maximumAttachmentBinaryBytes = 1 << 20
	maximumMessageTextBytes      = 1 << 20
)

type canonicalMessage struct {
	Content     string
	Attachments []guardclient.Attachment
}

func canonicalize(content []protocol.ConversationContentBlock) (canonicalMessage, error) {
	if len(content) == 0 || len(content) > maximumContentBlocks {
		return canonicalMessage{}, errors.New("conversation content is invalid")
	}
	parts := make([]string, 0, len(content))
	attachments := make([]guardclient.Attachment, 0)
	textBytes, binaryBytes := 0, 0
	for _, block := range content {
		encoded, err := json.Marshal(block)
		if err != nil {
			return canonicalMessage{}, errors.New("conversation content is invalid")
		}
		var header struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(encoded, &header) != nil {
			return canonicalMessage{}, errors.New("conversation content is invalid")
		}
		switch header.Type {
		case "text":
			var value struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if protocol.DecodeStrict(encoded, &value) != nil || value.Type != "text" || addBytes(&textBytes, len(value.Text), maximumMessageTextBytes) != nil {
				return canonicalMessage{}, errors.New("conversation content is invalid")
			}
			parts = append(parts, value.Text)
		case "image":
			var value struct {
				Type     string `json:"type"`
				MimeType string `json:"mimeType"`
				Data     string `json:"data"`
			}
			if protocol.DecodeStrict(encoded, &value) != nil || value.Type != "image" {
				return canonicalMessage{}, errors.New("conversation content is invalid")
			}
			decoded, err := base64.StdEncoding.DecodeString(value.Data)
			if err != nil || addBytes(&binaryBytes, len(decoded), maximumAttachmentBinaryBytes) != nil {
				clear(decoded)
				return canonicalMessage{}, errors.New("conversation image is invalid")
			}
			mediaType, err := mediaType(value.MimeType)
			if err != nil {
				clear(decoded)
				return canonicalMessage{}, err
			}
			id := fmt.Sprintf("attachment-%d", len(attachments)+1)
			parts = append(parts, fmt.Sprintf("[Explicit attachment: %s (%s)]", id, mediaType))
			attachments = append(attachments, guardclient.Attachment{ID: id, MediaType: mediaType, SHA256: digestBytes(decoded)})
			clear(decoded)
		case "resource":
			var value struct {
				Type     string                            `json:"type"`
				Resource protocol.ConversationTextResource `json:"resource"`
			}
			if protocol.DecodeStrict(encoded, &value) != nil || value.Type != "resource" || len(value.Resource.Text) > maximumAttachmentTextBytes ||
				addBytes(&textBytes, len(value.Resource.Text), maximumMessageTextBytes) != nil {
				return canonicalMessage{}, errors.New("conversation resource is invalid")
			}
			configuredMediaType := "text/plain; charset=utf-8"
			if value.Resource.MimeType != nil {
				configuredMediaType = *value.Resource.MimeType
			}
			mediaType, err := mediaType(configuredMediaType)
			if err != nil {
				return canonicalMessage{}, err
			}
			id := fmt.Sprintf("attachment-%d", len(attachments)+1)
			parts = append(parts, fmt.Sprintf("[Explicit attachment: %s (%s)]", id, mediaType))
			attachments = append(attachments, guardclient.Attachment{
				ID: id, MediaType: mediaType, SHA256: digestBytes([]byte(value.Resource.Text)), Text: value.Resource.Text,
			})
		case "resource_link":
			var value struct {
				Type string `json:"type"`
				Name string `json:"name"`
				URI  string `json:"uri"`
			}
			if protocol.DecodeStrict(encoded, &value) != nil || value.Type != "resource_link" {
				return canonicalMessage{}, errors.New("conversation resource link is invalid")
			}
			var link bytes.Buffer
			encoder := json.NewEncoder(&link)
			encoder.SetEscapeHTML(false)
			if err := encoder.Encode(struct {
				Name string `json:"name"`
				URI  string `json:"uri"`
			}{Name: value.Name, URI: value.URI}); err != nil {
				return canonicalMessage{}, errors.New("conversation resource link is invalid")
			}
			part := "[Explicit resource link: " + strings.TrimSuffix(link.String(), "\n") + "]"
			if addBytes(&textBytes, len(part), maximumMessageTextBytes) != nil {
				return canonicalMessage{}, errors.New("conversation resource link is invalid")
			}
			parts = append(parts, part)
		default:
			return canonicalMessage{}, errors.New("conversation content type is invalid")
		}
		if len(attachments) > maximumAttachments {
			return canonicalMessage{}, errors.New("conversation has too many attachments")
		}
	}
	message := strings.Join(parts, "\n")
	if strings.TrimSpace(message) == "" || len(message) > maximumMessageTextBytes {
		return canonicalMessage{}, errors.New("conversation message is invalid")
	}
	return canonicalMessage{Content: message, Attachments: attachments}, nil
}

func mediaType(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 160 || strings.ContainsAny(value, "\r\n") {
		return "", errors.New("conversation attachment media type is invalid")
	}
	return value, nil
}

func addBytes(total *int, amount, maximum int) error {
	if amount < 0 || *total > maximum-amount {
		return errors.New("conversation content exceeds the size limit")
	}
	*total += amount
	return nil
}

func digestBytes(value []byte) string {
	digest := sha256.Sum256(value)
	return hex.EncodeToString(digest[:])
}
