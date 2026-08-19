package versioning

import (
	"crypto/sha256"
	"encoding/hex"
)

func fmtChecksum(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}
