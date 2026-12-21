package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleRoutesRejectsBadRequests(t *testing.T) {
	for name, tc := range map[string]struct {
		url  string
		want int
	}{
		"missing to":    {"/api/routes?from=a", http.StatusBadRequest},
		"too many vias": {"/api/routes?from=a&to=b" + strings.Repeat("&via_patterns=c", 6), http.StatusBadRequest},
		"long name":     {"/api/routes?from=" + strings.Repeat("a", 51) + "&to=b", http.StatusBadRequest},
		"health":        {"/health", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		NewMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if rec.Code != tc.want {
			t.Errorf("%s: %d, want %d", name, rec.Code, tc.want)
		}
	}
}
