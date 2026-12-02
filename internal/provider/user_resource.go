package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
)

func (t userResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DefectDojo User",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "The username of the User",
				Required:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "The email address of the User",
				Required:            true,
			},
			"first_name": schema.StringAttribute{
				MarkdownDescription: "The first name of the User",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"last_name": schema.StringAttribute{
				MarkdownDescription: "The last name of the User",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"is_active": schema.BoolAttribute{
				MarkdownDescription: "Whether this user account is active",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"is_superuser": schema.BoolAttribute{
				MarkdownDescription: "Whether this user has all permissions without explicitly assigning them",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"is_staff": schema.BoolAttribute{
				MarkdownDescription: "Django staff flag",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "The password for the User. DefectDojo sets the password only at create. A changed password replaces the user. The replacement deletes the user and creates a new one with a new id. The API token of the old user stops working. The provider does not send a password that you add to an existing user.",
				Optional:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(
						func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
							// The API never returns the password, so an imported user has none in state.
							resp.RequiresReplace = !req.StateValue.IsNull() && !req.PlanValue.IsNull()
							if req.StateValue.IsNull() && !req.PlanValue.IsNull() {
								resp.Diagnostics.AddAttributeWarning(req.Path, "Password Not Applied",
									"DefectDojo sets the password only at create. This user exists already, so the provider does not send the new password. To set the password, replace the user.")
							}
						},
						"DefectDojo sets the password only at create. A changed password replaces the user.",
						"DefectDojo sets the password only at create. A changed password replaces the user.",
					),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

type userResourceData struct {
	Username    types.String `tfsdk:"username" ddField:"Username"`
	Email       types.String `tfsdk:"email" ddField:"Email"`
	FirstName   types.String `tfsdk:"first_name" ddField:"FirstName"`
	LastName    types.String `tfsdk:"last_name" ddField:"LastName"`
	IsActive    types.Bool   `tfsdk:"is_active" ddField:"IsActive"`
	IsSuperuser types.Bool   `tfsdk:"is_superuser" ddField:"IsSuperuser"`
	IsStaff     types.Bool   `tfsdk:"is_staff" ddField:"IsStaff"`
	Password    types.String `tfsdk:"password"`
	Id          types.String `tfsdk:"id" ddField:"Id"`
}

type userDefectdojoResource struct {
	dd.User
	// Password is stored separately since it's not returned in API responses
	password *string
}

func userToRequest(u dd.User, password *string) dd.UserRequest {
	req := dd.UserRequest{
		Username:    u.Username,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		IsActive:    u.IsActive,
		IsSuperuser: u.IsSuperuser,
		IsStaff:     u.IsStaff,
		Password:    password,
	}
	// Email field: UserRequest uses openapi_types.Email same as User
	req.Email = u.Email
	return req
}

func (ddr *userDefectdojoResource) createApiCall(ctx context.Context, client *dd.ClientWithResponses) (int, []byte, error) {
	reqBody := userToRequest(ddr.User, ddr.password)
	apiResp, err := client.UsersCreateWithResponse(ctx, reqBody)
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON201 != nil {
		ddr.User = *apiResp.JSON201
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *userDefectdojoResource) readApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	apiResp, err := client.UsersRetrieveWithResponse(ctx, idNumber)
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON200 != nil {
		ddr.User = *apiResp.JSON200
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *userDefectdojoResource) updateApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	// Don't send password on update - DefectDojo API does not allow password updates via API
	reqBody := userToRequest(ddr.User, nil)
	apiResp, err := client.UsersUpdateWithResponse(ctx, idNumber, reqBody)
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON200 != nil {
		ddr.User = *apiResp.JSON200
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *userDefectdojoResource) deleteApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	apiResp, err := client.UsersDestroyWithResponse(ctx, idNumber)
	if err != nil {
		return 0, nil, err
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

type userResource struct {
	terraformResource
}

var _ resource.Resource = &userResource{}
var _ resource.ResourceWithImportState = &userResource{}

func NewUserResource() resource.Resource {
	return &userResource{
		terraformResource: terraformResource{
			typeName:     "defectdojo_user",
			dataProvider: userDataProvider{},
		},
	}
}

func (r userResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

type userDataProvider struct{}

func (r userDataProvider) getData(ctx context.Context, getter dataGetter) (terraformResourceData, diag.Diagnostics) {
	var data userResourceData
	diags := getter.Get(ctx, &data)
	return &data, diags
}

func (d *userResourceData) id() types.String {
	return d.Id
}

func (d *userResourceData) setId(v types.String) { d.Id = v }

func (r userDataProvider) nameFromData(data terraformResourceData) (string, bool) {
	d := data.(*userResourceData)
	if !d.Username.IsNull() && !d.Username.IsUnknown() {
		return d.Username.ValueString(), true
	}
	return "", false
}

func (r userDataProvider) listByName(ctx context.Context, client *dd.ClientWithResponses, name string, data terraformResourceData) error {
	// The username filter matches substrings, so the exact user can be on any page.
	users, err := listAllPages(func(offset int) ([]dd.User, bool, error) {
		apiResp, err := client.UsersListWithResponse(ctx, &dd.UsersListParams{
			Username: &name,
			Offset:   &offset,
		})
		if err != nil {
			return nil, false, fmt.Errorf("error listing users: %w", err)
		}
		if apiResp.StatusCode() != 200 || apiResp.JSON200 == nil {
			return nil, false, fmt.Errorf("unexpected API response: status %d, body: %s", apiResp.StatusCode(), string(apiResp.Body))
		}
		return apiResp.JSON200.Results, apiResp.JSON200.Next != nil, nil
	})
	if err != nil {
		return err
	}
	var matched []dd.User
	for _, u := range users {
		if strings.EqualFold(u.Username, name) {
			matched = append(matched, u)
		}
	}
	if len(matched) == 0 {
		return fmt.Errorf("no user found with username %q", name)
	}
	if len(matched) > 1 {
		return fmt.Errorf("%d users matched username %q, expected exactly 1", len(matched), name)
	}
	if matched[0].Id != nil {
		data.setId(types.StringValue(fmt.Sprintf("%d", *matched[0].Id)))
	}
	return nil
}

func (d *userResourceData) defectdojoResource() defectdojoResource {
	r := &userDefectdojoResource{User: dd.User{}}
	// Password is write-only; store separately so it can be passed to requests
	// but is not overwritten by API responses
	if !d.Password.IsNull() && !d.Password.IsUnknown() {
		p := d.Password.ValueString()
		r.password = &p
	}
	return r
}
