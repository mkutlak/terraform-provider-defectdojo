package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"gotest.tools/v3/assert"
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

func TestConfigureRejectsUnknownValue(t *testing.T) {
	ctx := context.Background()
	p := &DefectDojoProvider{}
	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, provider.SchemaRequest{}, schemaResp)

	raw := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
		"base_url": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"api_key":  tftypes.NewValue(tftypes.String, "token"),
		"username": tftypes.NewValue(tftypes.String, nil),
		"password": tftypes.NewValue(tftypes.String, nil),
	})
	resp := &provider.ConfigureResponse{}
	p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw}}, resp)

	assert.Equal(t, resp.Diagnostics.ErrorsCount(), 1)
	detail := resp.Diagnostics.Errors()[0].Detail()
	assert.Assert(t, strings.Contains(detail, "unknown value for base_url"), detail)
}
