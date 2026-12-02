package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"gotest.tools/v3/assert"
)

func TestUserResourcePopulate(t *testing.T) {
	expectedId := 99
	expectedUsername := "testuser"
	expectedEmail := openapi_types.Email("test@example.com")
	expectedFirstName := "Test"
	expectedLastName := "User"
	expectedIsActive := true
	expectedIsSuperuser := false
	expectedIsStaff := true

	ddUser := userDefectdojoResource{
		User: dd.User{
			Id:          &expectedId,
			Username:    expectedUsername,
			Email:       expectedEmail,
			FirstName:   &expectedFirstName,
			LastName:    &expectedLastName,
			IsActive:    &expectedIsActive,
			IsSuperuser: &expectedIsSuperuser,
			IsStaff:     &expectedIsStaff,
		},
	}

	userResource := userResourceData{}
	var terraformResource terraformResourceData = &userResource

	populateResourceData(context.Background(), failOnDiagErrors(t), &terraformResource, &ddUser)
	assert.Equal(t, userResource.Id.ValueString(), fmt.Sprint(expectedId))
	assert.Equal(t, userResource.Username.ValueString(), expectedUsername)
	assert.Equal(t, userResource.Email.ValueString(), string(expectedEmail))
	assert.Equal(t, userResource.FirstName.ValueString(), expectedFirstName)
	assert.Equal(t, userResource.LastName.ValueString(), expectedLastName)
	assert.Equal(t, userResource.IsActive.ValueBool(), expectedIsActive)
	assert.Equal(t, userResource.IsSuperuser.ValueBool(), expectedIsSuperuser)
	assert.Equal(t, userResource.IsStaff.ValueBool(), expectedIsStaff)
}

func TestUserResourcePopulateNils(t *testing.T) {
	ddUser := userDefectdojoResource{
		User: dd.User{},
	}

	userResource := userResourceData{}
	var terraformResource terraformResourceData = &userResource

	populateResourceData(context.Background(), failOnDiagErrors(t), &terraformResource, &ddUser)

	assert.Equal(t, userResource.Username.ValueString(), "")
	assert.Equal(t, userResource.FirstName.IsNull(), true)
	assert.Equal(t, userResource.LastName.IsNull(), true)
	assert.Equal(t, userResource.IsActive.IsNull(), true)
	assert.Equal(t, userResource.IsSuperuser.IsNull(), true)
	assert.Equal(t, userResource.IsStaff.IsNull(), true)
}

func TestUserResource__defectdojoResource(t *testing.T) {
	expectedUsername := "testuser"
	expectedEmail := "test@example.com"
	expectedFirstName := "Test"
	expectedLastName := "User"
	expectedIsActive := true
	expectedIsSuperuser := false
	expectedIsStaff := true

	userResource := userResourceData{
		Username:    types.StringValue(expectedUsername),
		Email:       types.StringValue(expectedEmail),
		FirstName:   types.StringValue(expectedFirstName),
		LastName:    types.StringValue(expectedLastName),
		IsActive:    types.BoolValue(expectedIsActive),
		IsSuperuser: types.BoolValue(expectedIsSuperuser),
		IsStaff:     types.BoolValue(expectedIsStaff),
	}

	ddResource := userResource.defectdojoResource()
	ddUser := ddResource.(*userDefectdojoResource)
	var terraformResource terraformResourceData = &userResource
	populateDefectdojoResource(context.Background(), failOnDiagErrors(t), terraformResource, &ddResource)

	assert.Equal(t, ddUser.Username, expectedUsername)
	assert.Equal(t, string(ddUser.Email), expectedEmail)
	assert.Equal(t, *ddUser.FirstName, expectedFirstName)
	assert.Equal(t, *ddUser.LastName, expectedLastName)
	assert.Equal(t, *ddUser.IsActive, expectedIsActive)
	assert.Equal(t, *ddUser.IsSuperuser, expectedIsSuperuser)
	assert.Equal(t, *ddUser.IsStaff, expectedIsStaff)
}

func TestUserResourcePasswordRequiresReplace(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	userResource{}.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	modifier := schemaResp.Schema.Attributes["password"].(schema.StringAttribute).PlanModifiers[0]

	// An update plan: both the prior state and the plan exist.
	raw := tftypes.NewValue(tftypes.String, "object")
	for _, tc := range []struct {
		name        string
		state, plan types.String
		want        bool
		warnings    int
	}{
		{"changed", types.StringValue("old"), types.StringValue("new"), true, 0},
		{"unchanged", types.StringValue("old"), types.StringValue("old"), false, 0},
		{"imported user gains a password", types.StringNull(), types.StringValue("new"), false, 1},
		{"password removed", types.StringValue("old"), types.StringNull(), false, 0},
	} {
		req := planmodifier.StringRequest{
			State:      tfsdk.State{Raw: raw},
			Plan:       tfsdk.Plan{Raw: raw},
			StateValue: tc.state,
			PlanValue:  tc.plan,
		}
		resp := &planmodifier.StringResponse{PlanValue: tc.plan}
		modifier.PlanModifyString(ctx, req, resp)
		assert.Equal(t, resp.RequiresReplace, tc.want, tc.name)
		assert.Equal(t, resp.Diagnostics.WarningsCount(), tc.warnings, tc.name)
		assert.Equal(t, resp.Diagnostics.ErrorsCount(), 0, tc.name)
	}
}

// The users list filter on username matches substrings, so "admin" also finds "admin-2" and the exact user can be on a later page.
func TestUserDataProviderListByNameReadsEveryPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, req.URL.Query().Get("username"), "admin")

		page := `{"count": 2, "next": "next", "results": [{"id": 2, "username": "admin-2"}]}`
		if req.URL.Query().Get("offset") == "1" {
			page = `{"count": 2, "results": [{"id": 1, "username": "admin"}]}`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(page))
	}))
	defer srv.Close()

	client, err := dd.NewClientWithResponses(srv.URL)
	assert.NilError(t, err)

	data := &userResourceData{}
	assert.NilError(t, userDataProvider{}.listByName(context.Background(), client, "admin", data))
	assert.Equal(t, data.Id.ValueString(), "1")
}
