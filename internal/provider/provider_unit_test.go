package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/assert"
)

// An SSO or proxy login page can answer the token request with 200 and an HTML body.
func TestNewClientTokenResponseWithoutJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>login</html>"))
	}))
	defer srv.Close()

	client, err := newClient(context.Background(), srv.URL, "", "admin", "secret")
	assert.ErrorContains(t, err, "not JSON")
	assert.Assert(t, client == nil)
}
