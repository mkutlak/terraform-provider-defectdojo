package provider

import (
	"context"
	"fmt"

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

func (t productTypeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DefectDojo Product Type",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Product Type",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the Product Type",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"critical_product": schema.BoolAttribute{
				MarkdownDescription: "Is this a critical Product Type",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"key_product": schema.BoolAttribute{
				MarkdownDescription: "Is this a key Product Type",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"authorized_users": schema.SetAttribute{
				MarkdownDescription: "The IDs of the users who are authorized on this Product Type. Replaces the product type member/group API removed in DefectDojo 3.x.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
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

type productTypeResourceData struct {
	Name            types.String `tfsdk:"name" ddField:"Name"`
	Description     types.String `tfsdk:"description" ddField:"Description"`
	CriticalProduct types.Bool   `tfsdk:"critical_product" ddField:"CriticalProduct"`
	KeyProduct      types.Bool   `tfsdk:"key_product" ddField:"KeyProduct"`
	AuthorizedUsers types.Set    `tfsdk:"authorized_users" ddField:"AuthorizedUsers"`
	Id              types.String `tfsdk:"id" ddField:"Id"`
}

type productTypeDefectdojoResource struct {
	dd.ProductType
}

// productTypeToRequest converts a ProductType (response model) to a ProductTypeRequest (request model).
func productTypeToRequest(pt dd.ProductType) dd.ProductTypeRequest {
	return dd.ProductTypeRequest{
		Name:            pt.Name,
		Description:     pt.Description,
		CriticalProduct: pt.CriticalProduct,
		KeyProduct:      pt.KeyProduct,
		AuthorizedUsers: pt.AuthorizedUsers,
	}
}

func (ddr *productTypeDefectdojoResource) createApiCall(ctx context.Context, client *dd.ClientWithResponses) (int, []byte, error) {
	reqBody := productTypeToRequest(ddr.ProductType)
	apiResp, err := client.ProductTypesCreateWithResponse(ctx, reqBody)
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON201 != nil {
		ddr.ProductType = *apiResp.JSON201
	}

	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *productTypeDefectdojoResource) readApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	apiResp, err := client.ProductTypesRetrieveWithResponse(ctx, idNumber, &dd.ProductTypesRetrieveParams{})
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON200 != nil {
		ddr.ProductType = *apiResp.JSON200
	}

	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *productTypeDefectdojoResource) updateApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	reqBody := productTypeToRequest(ddr.ProductType)
	apiResp, err := client.ProductTypesUpdateWithResponse(ctx, idNumber, reqBody)
	if err != nil {
		return 0, nil, err
	}
	if apiResp.JSON200 != nil {
		ddr.ProductType = *apiResp.JSON200
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

func (ddr *productTypeDefectdojoResource) deleteApiCall(ctx context.Context, client *dd.ClientWithResponses, idNumber int) (int, []byte, error) {
	apiResp, err := client.ProductTypesDestroyWithResponse(ctx, idNumber)
	if err != nil {
		return 0, nil, err
	}
	return apiResp.StatusCode(), apiResp.Body, nil
}

type productTypeResource struct {
	terraformResource
}

var _ resource.Resource = &productTypeResource{}
var _ resource.ResourceWithImportState = &productTypeResource{}

func NewProductTypeResource() resource.Resource {
	return &productTypeResource{
		terraformResource: terraformResource{
			typeName:     "defectdojo_product_type",
			dataProvider: productTypeDataProvider{},
		},
	}
}

func (r productTypeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_product_type"
}

type productTypeDataProvider struct{}

func (r productTypeDataProvider) getData(ctx context.Context, getter dataGetter) (terraformResourceData, diag.Diagnostics) {
	var data productTypeResourceData
	diags := getter.Get(ctx, &data)
	return &data, diags
}

func (d *productTypeResourceData) id() types.String {
	return d.Id
}

func (d *productTypeResourceData) setId(v types.String) { d.Id = v }

func (r productTypeDataProvider) nameFromData(data terraformResourceData) (string, bool) {
	d := data.(*productTypeResourceData)
	if !d.Name.IsNull() && !d.Name.IsUnknown() {
		return d.Name.ValueString(), true
	}
	return "", false
}

func (r productTypeDataProvider) listByName(ctx context.Context, client *dd.ClientWithResponses, name string, data terraformResourceData) error {
	apiResp, err := client.ProductTypesListWithResponse(ctx, &dd.ProductTypesListParams{
		Name: &name,
	})
	if err != nil {
		return fmt.Errorf("error listing product types: %w", err)
	}
	if apiResp.StatusCode() != 200 || apiResp.JSON200 == nil {
		return fmt.Errorf("unexpected API response: status %d, body: %s", apiResp.StatusCode(), string(apiResp.Body))
	}
	if apiResp.JSON200.Count == 0 {
		return fmt.Errorf("no product type found with name %q", name)
	}
	if apiResp.JSON200.Count > 1 {
		return fmt.Errorf("%d product types matched name %q, expected exactly 1", apiResp.JSON200.Count, name)
	}
	result := apiResp.JSON200.Results[0]
	if result.Id != nil {
		data.setId(types.StringValue(fmt.Sprintf("%d", *result.Id)))
	}
	return nil
}

func (d *productTypeResourceData) defectdojoResource() defectdojoResource {
	return &productTypeDefectdojoResource{
		ProductType: dd.ProductType{},
	}
}
