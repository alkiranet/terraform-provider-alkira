// Copyright (C) 2026 Alkira Inc. All Rights Reserved.

package alkira

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

const redactedValue = "[REDACTED]"

// Longest response body, in bytes, that an error message carries.
const maxErrorBodyBytes = 2048

// Headers whose values are session or API secrets.
var sensitiveHeaders = []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key"}

// JSON keys (lower-cased, without '_' or '-') whose values are always secret.
var sensitiveKeys = map[string]bool{
	"key":                true,
	"credentials":        true,
	"licensekey":         true,
	"registrationkey":    true,
	"fmcregistrationkey": true,
	"masterkey":          true,
	"sickey":             true,
	"activationkey":      true,
	"accountkey":         true,
	"privatekeyid":       true,
	"activationcode":     true,
	"configdata":         true,
}

// Substrings of a normalised JSON key that mark its value as secret.
var sensitiveKeyParts = []string{
	"password", "secret", "token", "privatekey", "presharedkey", "apikey",
	"authkey", "authenticationkey", "authvalue", "authcode", "sharedkey",
	"accesskey", "pinvalue",
}

// Suffixes that mark a key as a reference or a flag rather than the secret itself.
var nonSecretKeySuffixes = []string{"credentialid", "enabled", "type", "uri"}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(key))
	for _, suffix := range nonSecretKeySuffixes {
		if strings.HasSuffix(k, suffix) {
			return false
		}
	}
	if sensitiveKeys[k] {
		return true
	}
	for _, part := range sensitiveKeyParts {
		if strings.Contains(k, part) {
			return true
		}
	}
	return false
}

// redactHeaders returns a copy of h with session and API secrets masked.
func redactHeaders(h http.Header) http.Header {
	out := h.Clone()
	for _, name := range sensitiveHeaders {
		if _, ok := out[http.CanonicalHeaderKey(name)]; ok {
			out.Set(name, redactedValue)
		}
	}
	return out
}

// redactBody returns a JSON body with the values of secret fields masked, for logs and
// error messages. A JSON body with nothing to mask is returned unchanged. A body that is
// not a single valid JSON document cannot be masked field by field, so only its detected
// content type and length are returned.
func redactBody(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// json.Valid also rejects trailing data, which a single decoder pass accepts.
	if !json.Valid(data) {
		return fmt.Sprintf("[non-JSON body omitted: %s, %d bytes]", http.DetectContentType(data), len(data))
	}

	var v interface{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&v); err != nil {
		return redactedValue
	}

	v, changed := redactValue(v)
	if !changed {
		return string(data)
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return redactedValue
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

// errorBody returns a response body for an error message: redacted, then capped at
// maxErrorBodyBytes. Redaction comes first because a capped document no longer parses, so
// the byte count in the truncation marker is the length of the redacted body.
func errorBody(data []byte) string {
	s := redactBody(data)
	if len(s) <= maxErrorBodyBytes {
		return s
	}

	cut := maxErrorBodyBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s... [truncated, %d bytes total]", s[:cut], len(s))
}

func redactValue(v interface{}) (interface{}, bool) {
	changed := false
	switch val := v.(type) {
	case map[string]interface{}:
		for k, child := range val {
			if isSensitiveKey(k) {
				if child != nil && child != "" {
					val[k] = redactedValue
					changed = true
				}
				continue
			}
			if redacted, c := redactValue(child); c {
				val[k] = redacted
				changed = true
			}
		}
	case []interface{}:
		for i, child := range val {
			if redacted, c := redactValue(child); c {
				val[i] = redacted
				changed = true
			}
		}
	}
	return v, changed
}
