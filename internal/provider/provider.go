// Package provider defines the SwitchPost Terraform provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
	"github.com/switchpost/terraform-provider-switchpost/internal/datasources"
	"github.com/switchpost/terraform-provider-switchpost/internal/resources"
)

var _ provider.Provider = &SwitchPostProvider{}

// SwitchPostProvider defines the provider implementation.
type SwitchPostProvider struct {
	version string
}

type SwitchPostProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	APIKey   types.String `tfsdk:"api_key"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SwitchPostProvider{version: version}
	}
}

func (p *SwitchPostProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "switchpost"
	resp.Version = p.version
}

func (p *SwitchPostProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing SwitchPost task scheduling resources.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Description: "The SwitchPost API endpoint URL. Can also be set with SWITCHPOST_ENDPOINT.",
				Optional:    true,
			},
			"api_key": schema.StringAttribute{
				Description: "The SwitchPost API key. Can also be set with SWITCHPOST_API_KEY.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *SwitchPostProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config SwitchPostProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("SWITCHPOST_ENDPOINT")
	if !config.Endpoint.IsNull() {
		endpoint = config.Endpoint.ValueString()
	}
	if endpoint == "" {
		resp.Diagnostics.AddError("Missing Endpoint", "The provider endpoint must be set via the `endpoint` attribute or SWITCHPOST_ENDPOINT environment variable.")
		return
	}

	apiKey := os.Getenv("SWITCHPOST_API_KEY")
	if !config.APIKey.IsNull() {
		apiKey = config.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddError("Missing API Key", "The provider api_key must be set via the `api_key` attribute or SWITCHPOST_API_KEY environment variable.")
		return
	}

	c := client.New(endpoint, apiKey)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *SwitchPostProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewTaskResource,
		resources.NewTriggerResource,
		resources.NewPrincipalResource,
		resources.NewIAMMemberResource,
		resources.NewIAMBindingResource,
		resources.NewSettingsResource,
		resources.NewTenantResource,
	}
}

func (p *SwitchPostProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		datasources.NewTaskDataSource,
		datasources.NewTriggerDataSource,
		datasources.NewTenantDataSource,
		datasources.NewPrincipalDataSource,
	}
}
