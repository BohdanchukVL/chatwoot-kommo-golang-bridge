package chatwoot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func VerifySignature(payload []byte, signature string, secret string) error {
	if secret == "" {
		return nil
	}

	if signature == "" {
		return fmt.Errorf("signature header is empty")
	}

	sigHex := signature
	if len(signature) > 7 && signature[:7] == "sha256=" {
		sigHex = signature[7:]
	}

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return fmt.Errorf("invalid signature format: %w", err)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSignature := mac.Sum(nil)

	if !hmac.Equal(sigBytes, expectedSignature) {
		return fmt.Errorf("invalid signature")
	}

	return nil
}

