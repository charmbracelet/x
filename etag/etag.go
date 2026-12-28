// Package etag provides utilities for generating and handling ETag headers in
// HTTP requests and responses.
package etag

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
)

// Of returns the etag for the given data.
func Of(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf(`%x`, hash[:16])
}

// Request sets the `If-None-Match` header in the given request, appropriately
// quoting the etag value.
func Request(req *http.Request, etag string) {
	if etag == "" {
		return
	}
	req.Header.Add("If-None-Match", fmt.Sprintf(`"%s"`, etag))
}

// Response sets the `ETag` header in the given response writer, appropriately
// quoting the etag value.
func Response(w http.ResponseWriter, etag string) {
	if etag == "" {
		return
	}
	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, etag))
}

// Matches checks if the given request has `If-None-Match` header matching the
// given etag.
//
// As required by RFC 9110 for `If-None-Match`, the header may be `*` or a
// comma-separated list of etags, and weak etags (`W/"..."`) are compared by
// their value.
func Matches(r *http.Request, etag string) bool {
	if etag == "" {
		return false
	}
	etag = unquote(etag)
	for _, header := range r.Header.Values("If-None-Match") {
		for candidate := range strings.SplitSeq(header, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" || unquote(candidate) == etag {
				return true
			}
		}
	}
	return false
}

func unquote(s string) string {
	s = strings.TrimPrefix(s, "W/")
	return strings.TrimSuffix(strings.TrimPrefix(s, `"`), `"`)
}
