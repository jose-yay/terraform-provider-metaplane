
package provider

import (
	"context"
	"os"

	"terraform-provider-metaplane/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure MetaplaneProvider satisfies provider interface
var _ provider.Provider = &MetaplaneProvider{}

// MetaplaneProvider defines the provider implementation.
type MetaplaneProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// MetaplaneProviderModel describes the provider data model.
type MetaplaneProviderModel struct {
	APIEndpoint types.String `tfsdk:"api_endpoint"`
	APIToken    types.String `tfsdk:"api_token"`
}

func (p *MetaplaneProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "metaplane"
	resp.Version = p.version
}

func (p *MetaplaneProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with Metaplane API to manage monitors.",
		Attributes: map[string]schema.Attribute{
			"api_endpoint": schema.StringAttribute{
				Description: "URI for Metaplane API. May also be provided via METAPLANE_API_ENDPOINT environment variable. Defaults to https://dev.api.metaplane.dev/v1",
				Optional:    true,
			},
			"api_token": schema.StringAttribute{
				Description: "API Token for Metaplane API. May also be provided via METAPLANE_API_TOKEN environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *MetaplaneProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Metaplane client")

	// Retrieve provider data from configuration
	var config MetaplaneProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.
	if config.APIEndpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_endpoint"),
			"Unknown Metaplane API Endpoint",
			"The provider cannot create the Metaplane API client as there is an unknown configuration value for the Metaplane API endpoint. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the METAPLANE_API_ENDPOINT environment variable.",
		)
	}

	if config.APIToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_token"),
			"Unknown Metaplane API Token",
			"The provider cannot create the Metaplane API client as there is an unknown configuration value for the Metaplane API token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the METAPLANE_API_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.
	apiEndpoint := os.Getenv("METAPLANE_API_ENDPOINT")
	apiToken := os.Getenv("METAPLANE_API_TOKEN")

	if !config.APIEndpoint.IsNull() {
		apiEndpoint = config.APIEndpoint.ValueString()
	}

	if !config.APIToken.IsNull() {
		apiToken = config.APIToken.ValueString()
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.
	if apiToken == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_token"),
			"Missing Metaplane API Token",
			"The provider cannot create the Metaplane API client as there is a missing or empty value for the Metaplane API token. "+
				"Set the api_token value in the configuration or use the METAPLANE_API_TOKEN environment variable. "+
				"If either is already set, ensure the value is not empty. "+
				"You can generate a token at https://app.metaplane.dev/account/manage-tokens",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Set context fields for tracing
	ctx = tflog.SetField(ctx, "metaplane_api_endpoint", apiEndpoint)
	ctx = tflog.SetField(ctx, "metaplane_api_token", apiToken)

	// Mask sensitive token value
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "metaplane_api_token")

	tflog.Debug(ctx, "Creating Metaplane API client")

	// Create a new Metaplane client using the configuration values
	metaplaneClient, err := client.NewClient(apiEndpoint, apiToken)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Metaplane API Client",
			"An unexpected error occurred when creating the Metaplane API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Metaplane Client Error: "+err.Error(),
		)
		return
	}

	// Make the Metaplane client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = metaplaneClient
	resp.ResourceData = metaplaneClient

	tflog.Info(ctx, "Configured Metaplane client", map[string]any{"success": true})
}

func (p *MetaplaneProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
	}
}

func (p *MetaplaneProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewMonitorsDataSource,
		NewConnectionDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &MetaplaneProvider{
			version: version,
		}
	}
}
