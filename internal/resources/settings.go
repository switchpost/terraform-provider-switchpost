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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var _ resource.Resource = &SettingsResource{}

type SettingsResource struct {
	client *client.Client
}

type SettingsResourceModel struct {
	DefaultMaxAttempts      types.Int64  `tfsdk:"default_max_attempts"`
	DefaultInitialDelayMs   types.Int64  `tfsdk:"default_initial_delay_ms"`
	DefaultResultTTLSeconds types.Int64  `tfsdk:"default_result_ttl_seconds"`
	WebhookAllowedDomains   types.List   `tfsdk:"webhook_allowed_domains"`
	OAuthAutoProvisioning   types.Bool   `tfsdk:"oauth_auto_provisioning"`
	APIRateLimitPerMinute   types.Int64  `tfsdk:"api_rate_limit_per_minute"`
	APIRateLimitBurstSize   types.Int64  `tfsdk:"api_rate_limit_burst_size"`
	MaxBatchSize            types.Int64  `tfsdk:"max_batch_size"`
	DefaultPriority         types.Int64  `tfsdk:"default_priority"`
}

func NewSettingsResource() resource.Resource {
	return &SettingsResource{}
}

func (r *SettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_settings"
}

func (r *SettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages SwitchPost tenant settings.",
		Attributes: map[string]schema.Attribute{
			"default_max_attempts": schema.Int64Attribute{
				Description: "Default maximum retry attempts. Default 3.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(3),
			},
			"default_initial_delay_ms": schema.Int64Attribute{
				Description: "Default initial retry delay in milliseconds. Default 1000.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1000),
			},
			"default_result_ttl_seconds": schema.Int64Attribute{
				Description: "Default TTL for stored results. Null means no expiry.",
				Optional:    true,
			},
			"webhook_allowed_domains": schema.ListAttribute{
				Description: "Allowed domains for webhook URLs.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"oauth_auto_provisioning": schema.BoolAttribute{
				Description: "Auto-provision users from OAuth. Default false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"api_rate_limit_per_minute": schema.Int64Attribute{
				Description: "API rate limit per minute per principal. Default 600.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(600),
			},
			"api_rate_limit_burst_size": schema.Int64Attribute{
				Description: "API rate limit burst size. Default 100.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(100),
			},
			"max_batch_size": schema.Int64Attribute{
				Description: "Maximum items per batch submission. Default 100.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(100),
			},
			"default_priority": schema.Int64Attribute{
				Description: "Default run priority (0-10). Default 5.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(5),
			},
		},
	}
}

func (r *SettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings := r.modelToAPI(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateSettings(ctx, settings)
	if err != nil {
		resp.Diagnostics.AddError("Error creating settings", err.Error())
		return
	}

	r.apiToModel(ctx, updated, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.GetSettings(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading settings", err.Error())
		return
	}

	r.apiToModel(ctx, settings, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *SettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings := r.modelToAPI(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateSettings(ctx, settings)
	if err != nil {
		resp.Diagnostics.AddError("Error updating settings", err.Error())
		return
	}

	r.apiToModel(ctx, updated, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Settings can't be deleted — reset to defaults.
	defaults := &client.TenantSettings{
		DefaultMaxAttempts:    3,
		DefaultInitialDelayMs: 1000,
		OAuthAutoProvisioning: false,
		APIRateLimitPerMinute: 600,
		APIRateLimitBurstSize: 100,
		MaxBatchSize:          100,
		DefaultPriority:       5,
	}
	if _, err := r.client.UpdateSettings(ctx, defaults); err != nil {
		resp.Diagnostics.AddError("Error resetting settings", err.Error())
	}
}

func (r *SettingsResource) modelToAPI(_ context.Context, m SettingsResourceModel, _ interface{}) *client.TenantSettings {
	s := &client.TenantSettings{
		DefaultMaxAttempts:    int(m.DefaultMaxAttempts.ValueInt64()),
		DefaultInitialDelayMs: int(m.DefaultInitialDelayMs.ValueInt64()),
		OAuthAutoProvisioning: m.OAuthAutoProvisioning.ValueBool(),
		APIRateLimitPerMinute: int(m.APIRateLimitPerMinute.ValueInt64()),
		APIRateLimitBurstSize: int(m.APIRateLimitBurstSize.ValueInt64()),
		MaxBatchSize:          int(m.MaxBatchSize.ValueInt64()),
		DefaultPriority:       int(m.DefaultPriority.ValueInt64()),
	}
	if !m.DefaultResultTTLSeconds.IsNull() {
		v := int(m.DefaultResultTTLSeconds.ValueInt64())
		s.DefaultResultTTLSeconds = &v
	}
	return s
}

func (r *SettingsResource) apiToModel(_ context.Context, s *client.TenantSettings, m *SettingsResourceModel, _ interface{}) {
	m.DefaultMaxAttempts = types.Int64Value(int64(s.DefaultMaxAttempts))
	m.DefaultInitialDelayMs = types.Int64Value(int64(s.DefaultInitialDelayMs))
	m.OAuthAutoProvisioning = types.BoolValue(s.OAuthAutoProvisioning)
	m.APIRateLimitPerMinute = types.Int64Value(int64(s.APIRateLimitPerMinute))
	m.APIRateLimitBurstSize = types.Int64Value(int64(s.APIRateLimitBurstSize))
	m.MaxBatchSize = types.Int64Value(int64(s.MaxBatchSize))
	m.DefaultPriority = types.Int64Value(int64(s.DefaultPriority))

	if s.DefaultResultTTLSeconds != nil {
		m.DefaultResultTTLSeconds = types.Int64Value(int64(*s.DefaultResultTTLSeconds))
	} else {
		m.DefaultResultTTLSeconds = types.Int64Null()
	}

}
