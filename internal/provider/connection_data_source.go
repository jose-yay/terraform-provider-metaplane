
package provider

import (
	"context"
	"fmt"

	"terraform-provider-metaplane/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &connectionDataSource{}
	_ datasource.DataSourceWithConfigure = &connectionDataSource{}
)

// NewConnectionDataSource is a helper function to simplify the provider implementation.
func NewConnectionDataSource() datasource.DataSource {
	return &connectionDataSource{}
}

// connectionDataSource is the data source implementation.
type connectionDataSource struct {
	client *client.MetaplaneClient
}

// connectionDataSourceModel maps the data source schema data.
type connectionDataSourceModel struct {
	Name      types.String `tfsdk:"name"`
	ID        types.String `tfsdk:"id"`
	Type      types.String `tfsdk:"type"`
	IsEnabled types.Bool   `tfsdk:"is_enabled"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
	Status    types.String `tfsdk:"status"`
}

// Metadata returns the data source type name.
func (d *connectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_connection"
}

// Schema defines the schema for the data source.
func (d *connectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a Metaplane connection by name. This is useful for looking up connection IDs dynamically instead of hardcoding UUIDs.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "The name of the connection to look up.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "The unique identifier of the connection (UUID).",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the connection (e.g., snowflake, tableau, dbt_core, dbt).",
				Computed:    true,
			},
			"is_enabled": schema.BoolAttribute{
				Description: "Whether the connection is enabled.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the connection was created (ISO 8601 format).",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the connection was last updated (ISO 8601 format).",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "The status of the connection (e.g., active).",
				Computed:    true,
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *connectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.MetaplaneClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.MetaplaneClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

// Read refreshes the Terraform state with the latest data.
func (d *connectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state connectionDataSourceModel

	// Read the name from the configuration
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading connection data source", map[string]any{
		"name": state.Name.ValueString(),
	})

	// Get all connections from the API
	connections, err := d.client.GetConnections(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Metaplane Connections",
			err.Error(),
		)
		return
	}

	// Find the connection by name
	var foundConnection *client.Connection
	for _, conn := range connections {
		if conn.Name == state.Name.ValueString() {
			foundConnection = &conn
			break
		}
	}

	if foundConnection == nil {
		resp.Diagnostics.AddError(
			"Connection Not Found",
			fmt.Sprintf("No connection found with name: %s", state.Name.ValueString()),
		)
		return
	}

	// Map response to state
	state.ID = types.StringValue(foundConnection.ID)
	state.Type = types.StringValue(foundConnection.Type)
	state.IsEnabled = types.BoolValue(foundConnection.IsEnabled)
	state.CreatedAt = types.StringValue(foundConnection.CreatedAt)
	state.UpdatedAt = types.StringValue(foundConnection.UpdatedAt)
	state.Status = types.StringValue(foundConnection.Status)

	tflog.Debug(ctx, "Successfully read connection data source", map[string]any{
		"name": foundConnection.Name,
		"id":   foundConnection.ID,
	})

	// Set state
	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
