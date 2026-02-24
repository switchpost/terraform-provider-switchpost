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

package resources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var (
	_ resource.Resource                = &PrincipalResource{}
	_ resource.ResourceWithImportState = &PrincipalResource{}
)

type PrincipalResource struct {
	client *client.Client
}

type PrincipalResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Type      types.String `tfsdk:"type"`
	ExpiresAt types.String `tfsdk:"expires_at"`
	APIKey    types.String `tfsdk:"api_key"`
}

func NewPrincipalResource() resource.Resource {
	return &PrincipalResource{}
}

func (r *PrincipalResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_principal"
}

func (r *PrincipalResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a SwitchPost principal (API key).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name for the principal.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Description: "Principal type. Currently only 'api_key' is supported.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"expires_at": schema.StringAttribute{
				Description: "Optional expiration timestamp (RFC3339).",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"api_key": schema.StringAttribute{
				Description: "The raw API key. Only available at creation time.",
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *PrincipalResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = c
}

func (r *PrincipalResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PrincipalResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p := &client.Principal{
		Name: plan.Name.ValueString(),
		Type: plan.Type.ValueString(),
	}
	if !plan.ExpiresAt.IsNull() {
		v := plan.ExpiresAt.ValueString()
		p.ExpiresAt = &v
	}

	created, err := r.client.CreatePrincipal(ctx, p)
	if err != nil {
		resp.Diagnostics.AddError("Error creating principal", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	if created.APIKey != nil {
		plan.APIKey = types.StringValue(*created.APIKey)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PrincipalResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state PrincipalResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p, err := r.client.GetPrincipal(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading principal", err.Error())
		return
	}

	state.Name = types.StringValue(p.Name)
	state.Type = types.StringValue(p.Type)
	if p.ExpiresAt != nil {
		state.ExpiresAt = types.StringValue(*p.ExpiresAt)
	}
	// api_key is preserved from state (only available at creation)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *PrincipalResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Principals are immutable — all changes require replacement.
	resp.Diagnostics.AddError("Update not supported", "Principals cannot be updated. All attribute changes require replacement.")
}

func (r *PrincipalResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PrincipalResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeletePrincipal(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting principal", err.Error())
	}
}

func (r *PrincipalResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	p, err := r.client.GetPrincipal(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing principal", err.Error())
		return
	}

	model := PrincipalResourceModel{
		ID:     types.StringValue(p.ID),
		Name:   types.StringValue(p.Name),
		Type:   types.StringValue(p.Type),
		APIKey: types.StringValue(""), // Not recoverable after creation
	}
	if p.ExpiresAt != nil {
		model.ExpiresAt = types.StringValue(*p.ExpiresAt)
	} else {
		model.ExpiresAt = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
