package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (t productTypeDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for Defect Dojo Product Type. You can specify either the `id` or the `name` to look up the Product Type.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Product Type",
				Optional:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the Product Type",
				Computed:            true,
			},
			"critical_product": schema.BoolAttribute{
				MarkdownDescription: "Is this a critical Product Type",
				Computed:            true,
			},
			"key_product": schema.BoolAttribute{
				MarkdownDescription: "Is this a key Product Type",
				Computed:            true,
			},
			"authorized_users": schema.SetAttribute{
				MarkdownDescription: "The IDs of the users who are authorized on this Product Type. Replaces the product type member/group API removed in DefectDojo 3.x.",
				Computed:            true,
				ElementType:         types.Int64Type,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier",
				Optional:            true,
			},
		},
	}
}

type productTypeDataSource struct {
	terraformDatasource
}

func (d productTypeDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_product_type"
}

func NewProductTypeDataSource() datasource.DataSource {
	return &productTypeDataSource{
		terraformDatasource: terraformDatasource{dataProvider: productTypeDataProvider{}},
	}
}
