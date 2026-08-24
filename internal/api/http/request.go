package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func queryInt(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	var n int
	_, _ = fmt.Sscan(v, &n)
	return n
}
