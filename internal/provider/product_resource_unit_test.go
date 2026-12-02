package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	dd "github.com/mkutlak/terraform-provider-defectdojo/internal/ddclient"
	"gotest.tools/v3/assert"
)

func TestProductResourcePopulate(t *testing.T) {
	expectedId := 99
	expectedDescription := "A Description"
	expectedName := "A Name"
	expectedBusinessCriticality := "medium"
	expectedPlatform := "web"
	expectedLifecycle := "construction"
	expectedOrigin := "internal"
	expectedRevenue := "1,000,000.00"

	expectedEnableFullRiskAcceptance := true
	expectedEnableSimpleRiskAcceptance := true
	expectedExternalAudience := true
	expectedInternetAccessible := true

	expectedProductTypeId := 42
	expectedProdNumericGrade := 43
	expectedProductManagerId := 44
	expectedTeamManagerId := 45
	expectedTechnicalContactId := 46
	expectedUserRecords := 47

	expectedTags := []string{"foo", "bar", "baz"}
	expectedTagsSet := types.SetValueMust(
		types.StringType,
		[]attr.Value{
			types.StringValue("foo"),
			types.StringValue("bar"),
			types.StringValue("baz"),
		},
	)

	expectedRegulations := []int{99, 100, 101}

	expectedRegulationsSet := types.SetValueMust(
		types.Int64Type,
		[]attr.Value{
			types.Int64Value(99),
			types.Int64Value(100),
			types.Int64Value(101),
		},
	)

	expectedAuthorizedUsers := []int{7, 8}

	expectedAuthorizedUsersSet := types.SetValueMust(
		types.Int64Type,
		[]attr.Value{
			types.Int64Value(7),
			types.Int64Value(8),
		},
	)

	ddProduct := productDefectdojoResource{
		Product: dd.Product{
			Id:                         &expectedId,
			Description:                expectedDescription,
			Name:                       expectedName,
			Revenue:                    &expectedRevenue,
			BusinessCriticality:        (*dd.ProductBusinessCriticality)(&expectedBusinessCriticality),
			Platform:                   &expectedPlatform,
			Lifecycle:                  &expectedLifecycle,
			Origin:                     &expectedOrigin,
			EnableFullRiskAcceptance:   &expectedEnableFullRiskAcceptance,
			EnableSimpleRiskAcceptance: &expectedEnableSimpleRiskAcceptance,
			ExternalAudience:           &expectedExternalAudience,
			InternetAccessible:         &expectedInternetAccessible,
			ProdType:                   expectedProductTypeId,
			ProdNumericGrade:           &expectedProdNumericGrade,
			ProductManager:             &expectedProductManagerId,
			TeamManager:                &expectedTeamManagerId,
			TechnicalContact:           &expectedTechnicalContactId,
			UserRecords:                &expectedUserRecords,
			Tags:                       &expectedTags,
			Regulations:                &expectedRegulations,
			AuthorizedUsers:            &expectedAuthorizedUsers,
		},
	}

	productResource := productResourceData{}
	var terraformResource terraformResourceData = &productResource

	populateResourceData(context.Background(), &diag.Diagnostics{}, &terraformResource, &ddProduct)
	assert.Equal(t, productResource.Id.ValueString(), fmt.Sprint(expectedId))
	assert.Equal(t, productResource.Description.ValueString(), expectedDescription)
	assert.Equal(t, productResource.Name.ValueString(), expectedName)
	assert.Equal(t, productResource.Revenue.ValueString(), expectedRevenue)
	assert.Equal(t, productResource.BusinessCriticality.ValueString(), expectedBusinessCriticality)
	assert.Equal(t, productResource.Platform.ValueString(), expectedPlatform)
	assert.Equal(t, productResource.Lifecycle.ValueString(), expectedLifecycle)
	assert.Equal(t, productResource.Origin.ValueString(), expectedOrigin)
	assert.Equal(t, productResource.EnableFullRiskAcceptance.ValueBool(), expectedEnableFullRiskAcceptance)
	assert.Equal(t, productResource.EnableSimpleRiskAcceptance.ValueBool(), expectedEnableSimpleRiskAcceptance)
	assert.Equal(t, productResource.ExternalAudience.ValueBool(), expectedExternalAudience)
	assert.Equal(t, productResource.InternetAccessible.ValueBool(), expectedInternetAccessible)
	assert.Equal(t, productResource.ProductTypeId.ValueInt64(), (int64)(expectedProductTypeId))
	assert.Equal(t, productResource.ProdNumericGrade.ValueInt64(), (int64)(expectedProdNumericGrade))
	assert.Equal(t, productResource.ProductManagerId.ValueInt64(), (int64)(expectedProductManagerId))
	assert.Equal(t, productResource.TeamManagerId.ValueInt64(), (int64)(expectedTeamManagerId))
	assert.Equal(t, productResource.TechnicalContactId.ValueInt64(), (int64)(expectedTechnicalContactId))
	assert.Equal(t, productResource.UserRecords.ValueInt64(), (int64)(expectedUserRecords))
	assert.DeepEqual(t, productResource.Tags, expectedTagsSet)
	assert.DeepEqual(t, productResource.RegulationIds, expectedRegulationsSet)
	assert.DeepEqual(t, productResource.AuthorizedUsers, expectedAuthorizedUsersSet)

	ddProduct = productDefectdojoResource{
		Product: dd.Product{},
	}
	populateResourceData(context.Background(), &diag.Diagnostics{}, &terraformResource, &ddProduct)

	nilStringSet := types.SetNull(types.StringType)
	nilInt64Set := types.SetNull(types.Int64Type)

	assert.Equal(t, productResource.Description.ValueString(), "")
	assert.Equal(t, productResource.Name.ValueString(), "")
	assert.Equal(t, productResource.Revenue.IsNull(), true)
	assert.Equal(t, productResource.BusinessCriticality.IsNull(), true)
	assert.Equal(t, productResource.Platform.IsNull(), true)
	assert.Equal(t, productResource.Lifecycle.IsNull(), true)
	assert.Equal(t, productResource.Origin.IsNull(), true)
	assert.Equal(t, productResource.EnableFullRiskAcceptance.IsNull(), true)
	assert.Equal(t, productResource.EnableSimpleRiskAcceptance.IsNull(), true)
	assert.Equal(t, productResource.ExternalAudience.IsNull(), true)
	assert.Equal(t, productResource.InternetAccessible.IsNull(), true)
	assert.Equal(t, productResource.ProductTypeId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.ProdNumericGrade.IsNull(), true)
	assert.Equal(t, productResource.ProductManagerId.IsNull(), true)
	assert.Equal(t, productResource.TeamManagerId.IsNull(), true)
	assert.Equal(t, productResource.TechnicalContactId.IsNull(), true)
	assert.Equal(t, productResource.UserRecords.IsNull(), true)
	assert.DeepEqual(t, productResource.Tags, nilStringSet)
	assert.DeepEqual(t, productResource.RegulationIds, nilInt64Set)
	assert.DeepEqual(t, productResource.AuthorizedUsers, nilInt64Set)
}
func TestProductResourcePopulateNils(t *testing.T) {

	nilStringSet := types.SetNull(types.StringType)
	nilInt64Set := types.SetNull(types.Int64Type)

	productResource := productResourceData{}
	var terraformResource terraformResourceData = &productResource

	assert.Equal(t, productResource.Description.ValueString(), "")
	assert.Equal(t, productResource.Name.ValueString(), "")
	assert.Equal(t, productResource.Revenue.ValueString(), "")
	assert.Equal(t, productResource.BusinessCriticality.ValueString(), "")
	assert.Equal(t, productResource.Platform.ValueString(), "")
	assert.Equal(t, productResource.Lifecycle.ValueString(), "")
	assert.Equal(t, productResource.Origin.ValueString(), "")
	assert.Equal(t, productResource.EnableFullRiskAcceptance.ValueBool(), false)
	assert.Equal(t, productResource.EnableSimpleRiskAcceptance.ValueBool(), false)
	assert.Equal(t, productResource.ExternalAudience.ValueBool(), false)
	assert.Equal(t, productResource.InternetAccessible.ValueBool(), false)
	assert.Equal(t, productResource.ProductTypeId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.ProdNumericGrade.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.ProductManagerId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.TeamManagerId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.TechnicalContactId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.UserRecords.ValueInt64(), (int64)(0))

	assert.DeepEqual(t, productResource.Tags.Elements(), []attr.Value{})
	assert.DeepEqual(t, productResource.RegulationIds.Elements(), []attr.Value{})
	assert.DeepEqual(t, productResource.AuthorizedUsers.Elements(), []attr.Value{})

	ddProduct := productDefectdojoResource{
		Product: dd.Product{},
	}
	populateResourceData(context.Background(), &diag.Diagnostics{}, &terraformResource, &ddProduct)

	// still all empty/null values after running populate
	assert.Equal(t, productResource.Description.ValueString(), "")
	assert.Equal(t, productResource.Name.ValueString(), "")
	assert.Equal(t, productResource.Revenue.ValueString(), "")
	assert.Equal(t, productResource.BusinessCriticality.ValueString(), "")
	assert.Equal(t, productResource.Platform.ValueString(), "")
	assert.Equal(t, productResource.Lifecycle.ValueString(), "")
	assert.Equal(t, productResource.Origin.ValueString(), "")
	assert.Equal(t, productResource.EnableFullRiskAcceptance.ValueBool(), false)
	assert.Equal(t, productResource.EnableSimpleRiskAcceptance.ValueBool(), false)
	assert.Equal(t, productResource.ExternalAudience.ValueBool(), false)
	assert.Equal(t, productResource.InternetAccessible.ValueBool(), false)
	assert.Equal(t, productResource.ProductTypeId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.ProdNumericGrade.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.ProductManagerId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.TeamManagerId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.TechnicalContactId.ValueInt64(), (int64)(0))
	assert.Equal(t, productResource.UserRecords.ValueInt64(), (int64)(0))
	assert.DeepEqual(t, productResource.Tags, nilStringSet)
	assert.DeepEqual(t, productResource.RegulationIds, nilInt64Set)
	assert.DeepEqual(t, productResource.AuthorizedUsers, nilInt64Set)
}

func TestProductResource__defectdojoResource(t *testing.T) {
	//expectedId := 99
	expectedDescription := "A Description"
	expectedName := "A Name"
	expectedBusinessCriticality := "medium"
	expectedPlatform := "web"
	expectedLifecycle := "construction"
	expectedOrigin := "internal"
	expectedRevenue := "1,000,000.00"

	expectedEnableFullRiskAcceptance := true
	expectedEnableSimpleRiskAcceptance := true
	expectedExternalAudience := true
	expectedInternetAccessible := true

	expectedProductTypeId := 42
	expectedProdNumericGrade := 43
	expectedProductManagerId := 44
	expectedTeamManagerId := 45
	expectedTechnicalContactId := 46
	expectedUserRecords := 47

	expectedTags := []string{"foo", "bar", "baz"}
	expectedTagsSet := types.SetValueMust(
		types.StringType,
		[]attr.Value{
			types.StringValue("foo"),
			types.StringValue("bar"),
			types.StringValue("baz"),
		},
	)

	expectedRegulations := []int{99, 100, 101}

	expectedRegulationsSet := types.SetValueMust(
		types.Int64Type,
		[]attr.Value{
			types.Int64Value(99),
			types.Int64Value(100),
			types.Int64Value(101),
		},
	)

	expectedAuthorizedUsers := []int{7, 8}

	expectedAuthorizedUsersSet := types.SetValueMust(
		types.Int64Type,
		[]attr.Value{
			types.Int64Value(7),
			types.Int64Value(8),
		},
	)

	productResource := productResourceData{
		//Id:                  types.String{Value: fmt.Sprint(expectedId)},
		Name:                types.StringValue(expectedName),
		Description:         types.StringValue(expectedDescription),
		BusinessCriticality: types.StringValue(expectedBusinessCriticality),
		Platform:            types.StringValue(expectedPlatform),
		Lifecycle:           types.StringValue(expectedLifecycle),
		Origin:              types.StringValue(expectedOrigin),
		Revenue:             types.StringValue(expectedRevenue),

		EnableFullRiskAcceptance:   types.BoolValue(expectedEnableFullRiskAcceptance),
		EnableSimpleRiskAcceptance: types.BoolValue(expectedEnableSimpleRiskAcceptance),
		ExternalAudience:           types.BoolValue(expectedExternalAudience),
		InternetAccessible:         types.BoolValue(expectedInternetAccessible),

		ProductTypeId:      types.Int64Value(int64(expectedProductTypeId)),
		ProdNumericGrade:   types.Int64Value(int64(expectedProdNumericGrade)),
		ProductManagerId:   types.Int64Value(int64(expectedProductManagerId)),
		TeamManagerId:      types.Int64Value(int64(expectedTeamManagerId)),
		TechnicalContactId: types.Int64Value(int64(expectedTechnicalContactId)),
		UserRecords:        types.Int64Value(int64(expectedUserRecords)),

		Tags:            expectedTagsSet,
		RegulationIds:   expectedRegulationsSet,
		AuthorizedUsers: expectedAuthorizedUsersSet,
	}

	ddResource := productResource.defectdojoResource()
	ddProduct := ddResource.(*productDefectdojoResource)
	var terraformResource terraformResourceData = &productResource
	populateDefectdojoResource(context.Background(), &diag.Diagnostics{}, terraformResource, &ddResource)

	//assert.Equal(t, ddProduct.Id, expectedId)
	assert.Equal(t, ddProduct.Name, expectedName)
	assert.Equal(t, ddProduct.Description, expectedDescription)

	assert.Equal(t, (string)(*ddProduct.BusinessCriticality), expectedBusinessCriticality)
	assert.Equal(t, (string)(*ddProduct.Platform), expectedPlatform)
	assert.Equal(t, (string)(*ddProduct.Lifecycle), expectedLifecycle)
	assert.Equal(t, (string)(*ddProduct.Origin), expectedOrigin)
	assert.Equal(t, (string)(*ddProduct.Revenue), expectedRevenue)

	assert.Equal(t, *ddProduct.EnableFullRiskAcceptance, expectedEnableFullRiskAcceptance)
	assert.Equal(t, *ddProduct.EnableSimpleRiskAcceptance, expectedEnableSimpleRiskAcceptance)
	assert.Equal(t, *ddProduct.ExternalAudience, expectedExternalAudience)
	assert.Equal(t, *ddProduct.InternetAccessible, expectedInternetAccessible)

	assert.Equal(t, ddProduct.ProdType, expectedProductTypeId)
	assert.Equal(t, *ddProduct.ProdNumericGrade, expectedProdNumericGrade)
	assert.Equal(t, *ddProduct.ProductManager, expectedProductManagerId)
	assert.Equal(t, *ddProduct.TeamManager, expectedTeamManagerId)
	assert.Equal(t, *ddProduct.TechnicalContact, expectedTechnicalContactId)
	assert.Equal(t, *ddProduct.UserRecords, expectedUserRecords)

	assert.DeepEqual(t, *ddProduct.Tags, expectedTags)
	assert.DeepEqual(t, *ddProduct.Regulations, expectedRegulations)
	assert.DeepEqual(t, *ddProduct.AuthorizedUsers, expectedAuthorizedUsers)

	req := productToRequest(ddProduct.Product)
	assert.DeepEqual(t, *req.AuthorizedUsers, expectedAuthorizedUsers)
}

func TestProductResource__defectdojoResource_Nulls(t *testing.T) {
	var nilBusinessCriticality *dd.ProductBusinessCriticality
	var nilString *string
	var nilBool *bool
	var nilInt *int
	// var nilInts *[]int
	// var nilStrings *[]string

	productResource := productResourceData{
		Id:                  types.StringNull(),
		Name:                types.StringNull(),
		Description:         types.StringNull(),
		BusinessCriticality: types.StringNull(),
		Platform:            types.StringNull(),
		Lifecycle:           types.StringNull(),
		Origin:              types.StringNull(),
		Revenue:             types.StringNull(),

		EnableFullRiskAcceptance:   types.BoolNull(),
		EnableSimpleRiskAcceptance: types.BoolNull(),
		ExternalAudience:           types.BoolNull(),
		InternetAccessible:         types.BoolNull(),

		ProductTypeId:      types.Int64Null(),
		ProdNumericGrade:   types.Int64Null(),
		ProductManagerId:   types.Int64Null(),
		TeamManagerId:      types.Int64Null(),
		TechnicalContactId: types.Int64Null(),
		UserRecords:        types.Int64Null(),

		Tags:            types.SetNull(types.StringType),
		RegulationIds:   types.SetNull(types.Int64Type),
		AuthorizedUsers: types.SetNull(types.Int64Type),
	}

	ddResource := productResource.defectdojoResource()
	ddProduct := ddResource.(*productDefectdojoResource)
	var terraformResource terraformResourceData = &productResource
	populateDefectdojoResource(context.Background(), &diag.Diagnostics{}, terraformResource, &ddResource)

	assert.Equal(t, ddProduct.Id, nilInt)
	assert.Equal(t, ddProduct.Name, "")
	assert.Equal(t, ddProduct.Description, "")

	assert.Equal(t, ddProduct.BusinessCriticality, nilBusinessCriticality)
	assert.Equal(t, ddProduct.Platform, nilString)
	assert.Equal(t, ddProduct.Lifecycle, nilString)
	assert.Equal(t, ddProduct.Origin, nilString)
	assert.Equal(t, ddProduct.Revenue, nilString)

	assert.Equal(t, ddProduct.EnableFullRiskAcceptance, nilBool)
	assert.Equal(t, ddProduct.EnableSimpleRiskAcceptance, nilBool)
	assert.Equal(t, ddProduct.ExternalAudience, nilBool)
	assert.Equal(t, ddProduct.InternetAccessible, nilBool)

	assert.Equal(t, ddProduct.ProdType, 0)
	assert.Equal(t, ddProduct.ProdNumericGrade, nilInt)
	assert.Equal(t, ddProduct.ProductManager, nilInt)
	assert.Equal(t, ddProduct.TeamManager, nilInt)
	assert.Equal(t, ddProduct.TechnicalContact, nilInt)
	assert.Equal(t, ddProduct.UserRecords, nilInt)

	// Null TF values are skipped, so pointer fields remain nil
	var nilStringSlice *[]string
	var nilIntSlice *[]int
	assert.Equal(t, ddProduct.Tags, nilStringSlice)
	assert.Equal(t, ddProduct.Regulations, nilIntSlice)
	assert.Equal(t, ddProduct.AuthorizedUsers, nilIntSlice)
}

// TestProductResourcePopulateRevenue drives the ddFormat:"decimal" mechanism
// through the reflection engine itself, not just the helper underneath it.
//
// DefectDojo stores revenue as DecimalField(decimal_places=2), so a configured
// "100" is echoed back as "100.00". Without the tag the read path wrote the
// server's spelling over the practitioner's, state disagreed with config, and
// Terraform failed the apply with "Provider produced inconsistent result after
// apply". The drift row is the other half of that contract: preservation must
// not hide an out-of-band change.
func TestProductResourcePopulateRevenue(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured string
		server     string
		want       string
	}{
		{"the canonical rendering of the configured amount is folded back", "100", "100.00", "100"},
		{"a different amount is reported as drift", "100", "250.00", "250.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serverRevenue := tc.server
			ddProduct := productDefectdojoResource{
				Product: dd.Product{
					Name:        "A Name",
					Description: "A Description",
					Revenue:     &serverRevenue,
				},
			}

			productResource := productResourceData{Revenue: types.StringValue(tc.configured)}
			var terraformResource terraformResourceData = &productResource

			diags := diag.Diagnostics{}
			populateResourceData(context.Background(), &diags, &terraformResource, &ddProduct)

			assert.Equal(t, diags.HasError(), false)
			assert.Equal(t, productResource.Revenue.ValueString(), tc.want)

			// Negative control: an untagged string attribute must still take
			// the server's value verbatim, so the hook is not quietly applied
			// everywhere.
			assert.Equal(t, productResource.Description.ValueString(), "A Description")
		})
	}
}

// TestProductDescriptionValidator mirrors what DefectDojo 3.2.300 does with
// product.description. Every accepted value below was POSTed to
// /api/v2/products/ and read back unchanged; every rejected one is either a
// 400 or comes back rewritten.
//
// The validator exists because DRF trims the field - POST "  abc  " is a 201
// carrying "abc" - which is issue #23 again, so the whitespace has to be
// refused at plan time. It is not there to impose a minimum length or to ban
// newlines, and DefectDojo imposes neither.
func TestProductDescriptionValidator(t *testing.T) {
	t.Parallel()

	attr := resourceStringAttribute(t, "defectdojo_product", "description")
	for _, tc := range []struct {
		description string
		wantError   bool
	}{
		{"A Description", false},
		{"ab", false},
		// A one-character description is a perfectly ordinary value.
		{"d", false},
		// So is a multi-line one, on a field the UI renders as a textarea.
		{"line1\nline2", false},
		{"first\n\nthird", false},
		{"a\nb\nc\n\nd", false},
		// Whitespace inside the value survives the server's trim untouched.
		{"a  \n  b", false},
		{"has internal   spaces", false},

		// Trimmed by the server, so the applied value could never match the
		// configuration.
		{" abc", true},
		{"abc ", true},
		{"\nabc", true},
		{"abc\n", true},
		{"\tabc", true},
		{"  abc  ", true},
		{" ", true},
		// 400 "This field may not be blank."
		{"", true},
	} {
		got := runStringValidators(t, "description", attr, tc.description)
		if got == tc.wantError {
			continue
		}
		verb := "accepted"
		if got {
			verb = "rejected"
		}
		t.Errorf("description = %q was %s, but wantError=%v", tc.description, verb, tc.wantError)
	}
}

// TestProductLookupValidators mirrors DefectDojo 3.4.304. The server checks
// platform, life_cycle and origin against admin-editable lookup tables. Thus a
// custom value can be valid. The server stores "" as null. Thus "" can never
// match the configuration.
func TestProductLookupValidators(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"platform", "life_cycle", "origin"} {
		attr := resourceStringAttribute(t, "defectdojo_product", name)
		for _, tc := range []struct {
			value     string
			wantError bool
		}{
			{"web", false},
			{"a custom lookup value", false},
			{"", true},
		} {
			if got := runStringValidators(t, name, attr, tc.value); got != tc.wantError {
				t.Errorf("%s = %q: got error %v, want %v", name, tc.value, got, tc.wantError)
			}
		}
	}
}
