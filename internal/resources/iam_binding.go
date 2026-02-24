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
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var _ resource.Resource = &IAMBindingResource{}

type IAMBindingResource struct {
	client *client.Client
}

type IAMBindingResourceModel struct {
	Role         types.String `tfsdk:"role"`
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceID   types.String `tfsdk:"resource_id"`
	Members      types.Set    `tfsdk:"members"`
}

func NewIAMBindingResource() resource.Resource {
	return &IAMBindingResource{}
}

func (r *IAMBindingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iam_binding"
}

func (r *IAMBindingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an authoritative set of SwitchPost IAM policy bindings for a role on a resource. " +
			"Replaces any existing bindings for the specified role and resource combination.",
		Attributes: map[string]schema.Attribute{
			"role": schema.StringAttribute{
				Description: "The role to grant (e.g. roles/switchpost.admin).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_type": schema.StringAttribute{
				Description: "The resource type: 'tenant' or 'task'.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Description: "The resource ID to scope the binding to.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"members": schema.SetAttribute{
				Description: "The set of principal IDs that should have this role on this resource.",
				Required:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *IAMBindingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *IAMBindingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IAMBindingResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	members := r.extractMembers(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create a binding for each member.
	for _, principalID := range members {
		binding := &client.PolicyBinding{
			Role:         plan.Role.ValueString(),
			ResourceType: plan.ResourceType.ValueString(),
			ResourceID:   plan.ResourceID.ValueString(),
		}
		if _, err := r.client.CreateBinding(ctx, principalID, binding); err != nil {
			resp.Diagnostics.AddError(
				"Error creating IAM binding",
				fmt.Sprintf("Failed to create binding for principal %s: %s", principalID, err.Error()),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IAMBindingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IAMBindingResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	role := state.Role.ValueString()
	resType := state.ResourceType.ValueString()
	resID := state.ResourceID.ValueString()

	// Get the current members from state so we know which principals to query.
	stateMembers := r.extractMembers(ctx, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// For each member, check if the binding still exists.
	var currentMembers []string
	for _, principalID := range stateMembers {
		bindings, err := r.client.ListBindings(ctx, principalID)
		if err != nil {
			if client.IsNotFound(err) {
				// Principal was deleted; skip.
				continue
			}
			resp.Diagnostics.AddError("Error reading IAM bindings", err.Error())
			return
		}
		for _, b := range bindings.Items {
			if b.Role == role && b.ResourceType == resType && b.ResourceID == resID {
				currentMembers = append(currentMembers, principalID)
				break
			}
		}
	}

	if len(currentMembers) == 0 {
		resp.State.RemoveResource(ctx)
		return
	}

	sort.Strings(currentMembers)
	memberSet, diags := types.SetValueFrom(ctx, types.StringType, currentMembers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Members = memberSet
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IAMBindingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan IAMBindingResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state IAMBindingResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	planMembers := r.extractMembers(ctx, plan, &resp.Diagnostics)
	stateMembers := r.extractMembers(ctx, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	role := plan.Role.ValueString()
	resType := plan.ResourceType.ValueString()
	resID := plan.ResourceID.ValueString()

	planSet := toStringSet(planMembers)
	stateSet := toStringSet(stateMembers)

	// Add bindings for new members.
	for member := range planSet {
		if !stateSet[member] {
			binding := &client.PolicyBinding{
				Role:         role,
				ResourceType: resType,
				ResourceID:   resID,
			}
			if _, err := r.client.CreateBinding(ctx, member, binding); err != nil {
				resp.Diagnostics.AddError(
					"Error creating IAM binding",
					fmt.Sprintf("Failed to create binding for principal %s: %s", member, err.Error()),
				)
				return
			}
		}
	}

	// Remove bindings for removed members.
	for member := range stateSet {
		if !planSet[member] {
			if err := r.deleteBindingForPrincipal(ctx, member, role, resType, resID); err != nil {
				resp.Diagnostics.AddError(
					"Error deleting IAM binding",
					fmt.Sprintf("Failed to delete binding for principal %s: %s", member, err.Error()),
				)
				return
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IAMBindingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IAMBindingResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	members := r.extractMembers(ctx, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	role := state.Role.ValueString()
	resType := state.ResourceType.ValueString()
	resID := state.ResourceID.ValueString()

	var errs []string
	for _, principalID := range members {
		if err := r.deleteBindingForPrincipal(ctx, principalID, role, resType, resID); err != nil {
			errs = append(errs, fmt.Sprintf("principal %s: %s", principalID, err.Error()))
		}
	}

	if len(errs) > 0 {
		resp.Diagnostics.AddError("Error deleting IAM bindings", strings.Join(errs, "; "))
	}
}

// deleteBindingForPrincipal finds and deletes the specific binding for a
// principal matching the given role, resource type, and resource ID.
func (r *IAMBindingResource) deleteBindingForPrincipal(ctx context.Context, principalID, role, resType, resID string) error {
	bindings, err := r.client.ListBindings(ctx, principalID)
	if err != nil {
		if client.IsNotFound(err) {
			return nil // principal already gone
		}
		return err
	}
	for _, b := range bindings.Items {
		if b.Role == role && b.ResourceType == resType && b.ResourceID == resID {
			if err := r.client.DeleteBinding(ctx, b.ID); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

// extractMembers converts the Members set attribute into a sorted string slice.
func (r *IAMBindingResource) extractMembers(ctx context.Context, m IAMBindingResourceModel, diagnostics *diag.Diagnostics) []string {
	var members []string
	diagnostics.Append(m.Members.ElementsAs(ctx, &members, false)...)
	sort.Strings(members)
	return members
}

func toStringSet(s []string) map[string]bool {
	m := make(map[string]bool, len(s))
	for _, v := range s {
		m[v] = true
	}
	return m
}
