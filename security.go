package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// verifySignature makes sure GitHub isn't lying to us and actually sent this webhook
func verifySignature(r *http.Request, secret string) error {
	// grab the signature GitHub stuck in the header
	signature := r.Header.Get("X-Hub-Signature-256")
	if signature == "" {
		return fmt.Errorf("missing signature header")
	}

	// read the actual payload idk
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read body: %w", err)
	}

	// put the body back so we can read it again (annoying but necessary)
	r.Body = io.NopCloser(strings.NewReader(string(body)))

	// calculate what we think the signature should be based on our secret
	hash := hmac.New(sha256.New, []byte(secret))
	hash.Write(body)
	expectedSignature := "sha256=" + hex.EncodeToString(hash.Sum(nil))

	// compare them in a fancy constant-time way (what is this honestly, but security people say its important)
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("invalid signature")
	}

	return nil
}
