package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/securityprovider"
)

// DefectDojoProvider satisfies the tfsdk.Provider interface and usually is included
// with all Resource and DataSource implementations.
type DefectDojoProvider struct {
	// client can contain the upstream provider SDK or HTTP client used to
	// communicate with the upstream service. Resource and DataSource
	// implementations can then make calls using this client.
	client *dd.ClientWithResponses

	// configured is set to true at the end of the Configure method.
	// This can be used in Resource and DataSource implementations to verify
	// that the provider was previously configured.
	configured bool

	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// Ensure DefectDojoProvider satisfies various provider interfaces.
var _ provider.Provider = &DefectDojoProvider{}

// providerData can be used to store data from the Terraform configuration.
type providerData struct {
	BaseUrl  types.String `tfsdk:"base_url"`
	ApiKey   types.String `tfsdk:"api_key"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

func newClient(ctx context.Context, url string, token string, user string, pass string) (*dd.ClientWithResponses, error) {
	// shortcut: fixed timeout, add a provider attribute if an operation needs longer
	httpClient := dd.WithHTTPClient(&http.Client{Timeout: 5 * time.Minute})

	// if we have no api key but we do have a user and password explicitly set,
	// we can use the API to get the token dynamically instead.
	if token == "" && user != "" && pass != "" {
		tokenclient, err := dd.NewClientWithResponses(url, httpClient)
		if err != nil {
			return nil, fmt.Errorf("error instantiating the client: %w", err)
		}

		tokenResponse, err := tokenclient.ApiTokenAuthCreateWithResponse(ctx, dd.ApiTokenAuthCreateJSONRequestBody{
			Username: &user,
			Password: &pass,
		})

		if err != nil {
			return nil, fmt.Errorf("network error retrieving the token via the API: %s", err)
		}

		if tokenResponse.StatusCode() == 200 {
			if tokenResponse.JSON200 == nil {
				return nil, fmt.Errorf("error retrieving the api token via the API, the response has content type %q, not JSON", tokenResponse.HTTPResponse.Header.Get("Content-Type"))
			}
			if tokenResponse.JSON200.Token != nil {
				token = *tokenResponse.JSON200.Token
			}
		} else {
			return nil, fmt.Errorf("error retrieving the api token via the API, unexpected response code: %d", tokenResponse.StatusCode())
		}
	}

	if token == "" {
		return nil, fmt.Errorf("could not determine the api key for the defectdojo service: provide api_key (or DEFECTDOJO_APIKEY env var), or username + password (or DEFECTDOJO_USERNAME + DEFECTDOJO_PASSWORD env vars)")
	}

	tokenProvider, err := securityprovider.NewSecurityProviderApiKey("header", "Authorization", fmt.Sprintf("Token %s", token))
	if err != nil {
		return nil, fmt.Errorf("error instantiating the security provider: %w", err)
	}

	client, err := dd.NewClientWithResponses(url, httpClient, dd.WithRequestEditorFn(tokenProvider.Intercept))
	if err != nil {
		return nil, fmt.Errorf("error instantiating the client: %w", err)
	}

	return client, nil
}

func (p *DefectDojoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data providerData
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	if p.configured {
		resp.DataSourceData = p.client
		resp.ResourceData = p.client
		return
	}

	for _, a := range []struct {
		name, env string
		value     types.String
	}{
		{"base_url", "DEFECTDOJO_BASEURL", data.BaseUrl},
		{"api_key", "DEFECTDOJO_APIKEY", data.ApiKey},
		{"username", "DEFECTDOJO_USERNAME", data.Username},
		{"password", "DEFECTDOJO_PASSWORD", data.Password},
	} {
		if a.value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root(a.name),
				"Unknown Provider Configuration Value",
				fmt.Sprintf("The provider cannot use an unknown value for %s. Set a known value, or remove %s and set the %s environment variable.", a.name, a.name, a.env),
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		url   string
		token string
		user  string
		pass  string
	)

	if data.BaseUrl.IsNull() {
		url = os.Getenv("DEFECTDOJO_BASEURL")
	} else {
		url = data.BaseUrl.ValueString()
	}

	if url == "" {
		resp.Diagnostics.AddError(
			"Unable to configure provider",
			"Could not determine the url of the defectdojo service. No base_url value provided and no DEFECTDOJO_BASEURL environment variable.",
		)
		return
	}

	if !data.ApiKey.IsNull() {
		token = data.ApiKey.ValueString()
	} else {
		token = os.Getenv("DEFECTDOJO_APIKEY")
	}

	if !data.Username.IsNull() {
		user = data.Username.ValueString()
	} else {
		user = os.Getenv("DEFECTDOJO_USERNAME")
	}

	if !data.Password.IsNull() {
		pass = data.Password.ValueString()
	} else {
		pass = os.Getenv("DEFECTDOJO_PASSWORD")
	}

	client, err := newClient(ctx, url, token, user, pass)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to configure provider",
			err.Error(),
		)
		p.configured = false
		p.client = nil
		return
	}

	p.client = client
	p.configured = true

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *DefectDojoProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "defectdojo"
	resp.Version = p.version
}

func (p *DefectDojoProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProductResource,
		NewProductTypeResource,
		NewJiraProductConfigurationResource,
		NewDevelopmentEnvironmentResource,
		NewRegulationResource,
		NewToolTypeResource,
		NewToolConfigurationResource,
		NewSlaConfigurationResource,
		NewNoteTypeResource,
		NewNetworkLocationResource,
		NewLanguageTypeResource,
		NewUserResource,
		NewUserContactInfoResource,
		NewEngagementResource,
		NewEngagementPresetResource,
		NewDDTestResource,
		NewFindingTemplateResource,
		NewJiraInstanceResource,
		NewToolProductSettingsResource,
		NewProductAPIScanConfigurationResource,
		NewRiskAcceptanceResource,
		NewNotificationWebhookResource,
		NewUrlResource,
		NewLocationProductResource,
		NewMetadataResource,
		NewAnnouncementResource,
		NewNotificationsResource,
		NewSystemSettingsResource,
		NewCicdInfrastructureResource,
	}
}

func (p *DefectDojoProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProductDataSource,
		NewProductTypeDataSource,
		NewJiraProductConfigurationDataSource,
		NewDevelopmentEnvironmentDataSource,
		NewRegulationDataSource,
		NewToolTypeDataSource,
		NewToolConfigurationDataSource,
		NewSlaConfigurationDataSource,
		NewNoteTypeDataSource,
		NewNetworkLocationDataSource,
		NewLanguageTypeDataSource,
		NewUserDataSource,
		NewUserContactInfoDataSource,
		NewEngagementDataSource,
		NewEngagementPresetDataSource,
		NewDDTestDataSource,
		NewFindingTemplateDataSource,
		NewEndpointDataSource,
		NewJiraInstanceDataSource,
		NewToolProductSettingsDataSource,
		NewProductAPIScanConfigurationDataSource,
		NewRiskAcceptanceDataSource,
		NewNotificationWebhookDataSource,
		NewUrlDataSource,
		NewLocationProductDataSource,
		NewLocationDataSource,
		NewMetadataDataSource,
		NewUserProfileDataSource,
		NewAnnouncementDataSource,
		NewTestTypeDataSource,
		NewConfigurationPermissionDataSource,
		NewNotificationsDataSource,
		NewCicdInfrastructureDataSource,
	}
}

func (p *DefectDojoProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the defectdojo installation",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "The API Key used to authenticate to defectdojo",
				Optional:            true,
				Sensitive:           true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "The username used to authenticate to defectdojo. Has no effect if api_key is set.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "The password used to authenticate to defectdojo. Has no effect if api_key is set.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &DefectDojoProvider{
			version: version,
		}
	}
}
