// Copyright 2026 SwitchPost Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var _ datasource.DataSource = &PrincipalDataSource{}

type PrincipalDataSource struct {
	client *client.Client
}

type PrincipalDataSourceModel struct {
	ID    types.String `tfsdk:"id"`
	Type  types.String `tfsdk:"type"`
	Name  types.String `tfsdk:"name"`
	Email types.String `tfsdk:"email"`
}

func NewPrincipalDataSource() datasource.DataSource {
	return &PrincipalDataSource{}
}

func (d *PrincipalDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_principal"
}

func (d *PrincipalDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a SwitchPost principal by ID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The principal ID.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "The principal type: 'api_key' or 'user'.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The principal name.",
				Computed:    true,
			},
			"email": schema.StringAttribute{
				Description: "The principal email address (for user principals).",
				Computed:    true,
			},
		},
	}
}

func (d *PrincipalDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", "Expected *client.Client")
		return
	}
	d.client = c
}

func (d *PrincipalDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg PrincipalDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p, err := d.client.GetPrincipal(ctx, cfg.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading principal", err.Error())
		return
	}

	cfg.Type = types.StringValue(p.Type)
	cfg.Name = types.StringValue(p.Name)

	if p.Email != nil {
		cfg.Email = types.StringValue(*p.Email)
	} else {
		cfg.Email = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
