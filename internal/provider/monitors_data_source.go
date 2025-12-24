
package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"terraform-provider-metaplane/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &monitorDataSource{}
	_ datasource.DataSourceWithConfigure = &monitorDataSource{}
)

// NewMonitorsDataSource is a helper function to simplify the provider implementation.
func NewMonitorsDataSource() datasource.DataSource {
	return &monitorDataSource{}
}

// monitorDataSource is the data source implementation.
type monitorDataSource struct {
	client *client.MetaplaneClient
}

// monitorDataSourceModel maps the data source schema data.
// All fields are flattened for easier debugging and cleaner Terraform usage.
type monitorDataSourceModel struct {
	// Core fields
	ID                   types.String `tfsdk:"id"`
	Type                 types.String `tfsdk:"type"`
	GenericObjectSubtype types.String `tfsdk:"generic_object_subtype"`
	ValueType            types.String `tfsdk:"value_type"`
	CronTab              types.String `tfsdk:"cron_tab"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	IsEnabled            types.Bool   `tfsdk:"is_enabled"`
	CreatedAt            types.String `tfsdk:"created_at"`
	UpdatedAt            types.String `tfsdk:"updated_at"`
	AbsolutePath         types.String `tfsdk:"absolute_path"`
	EntityType           types.String `tfsdk:"entity_type"`
	ConnectionID         types.String `tfsdk:"connection_id"`
	MonitorTags          types.List   `tfsdk:"monitor_tags"`

	// Config fields (flattened from config object)
	ConfigCustomSql            types.String `tfsdk:"config_custom_sql"`
	ConfigCustomMetricUnitType types.String `tfsdk:"config_custom_metric_unit_type"`
	ConfigIncrementalClause    types.String `tfsdk:"config_incremental_clause"`
	ConfigCustomWhereClause    types.String `tfsdk:"config_custom_where_clause"`
	ConfigGroupByColumns       types.List   `tfsdk:"config_group_by_columns"`
	ConfigTimeZone             types.String `tfsdk:"config_time_zone"`

	// Config.AlertRule fields (flattened from config.alertRule object)
	ConfigAlertRuleNumFailuresBeforeAlert types.Int64   `tfsdk:"config_alert_rule_num_failures_before_alert"`
	ConfigAlertRuleSensitivity            types.Float64 `tfsdk:"config_alert_rule_sensitivity"`
	ConfigAlertRuleMonitorTypeOverride    types.String  `tfsdk:"config_alert_rule_monitor_type_override"`
	ConfigAlertRuleModelClassType         types.String  `tfsdk:"config_alert_rule_model_class_type"`
	ConfigAlertRuleModelBoundsOverride    types.String  `tfsdk:"config_alert_rule_model_bounds_override"`
	ConfigAlertRuleMinLowerBoundSize      types.Float64 `tfsdk:"config_alert_rule_min_lower_bound_size"`
	ConfigAlertRuleMinUpperBoundSize      types.Float64 `tfsdk:"config_alert_rule_min_upper_bound_size"`
	ConfigAlertRuleType                   types.String  `tfsdk:"config_alert_rule_type"`
}

// Metadata returns the data source type name.
func (d *monitorDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

// Schema defines the schema for the data source.
func (d *monitorDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a Metaplane monitor by ID.",
		Attributes: map[string]schema.Attribute{
			// Core fields
			"id": schema.StringAttribute{
				Description: "The unique identifier of the monitor.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the monitor (e.g., ROW_COUNT, FRESHNESS, CARDINALITY, etc.).",
				Computed:    true,
			},
			"generic_object_subtype": schema.StringAttribute{
				Description: "Subtype for generic objects.",
				Computed:    true,
			},
			"value_type": schema.StringAttribute{
				Description: "The value type (e.g., METRIC).",
				Computed:    true,
			},
			"cron_tab": schema.StringAttribute{
				Description: "Cron schedule for monitor runs (e.g., '0 0 * * *' for daily at midnight).",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the monitor.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "The description of the monitor.",
				Computed:    true,
			},
			"is_enabled": schema.BoolAttribute{
				Description: "Whether the monitor is enabled.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the monitor was created (ISO 8601 format).",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the monitor was last updated (ISO 8601 format).",
				Computed:    true,
			},
			"absolute_path": schema.StringAttribute{
				Description: "The absolute path (DATABASE.SCHEMA.TABLE or DATABASE.SCHEMA.TABLE.COLUMN).",
				Computed:    true,
			},
			"entity_type": schema.StringAttribute{
				Description: "The entity type (TABLE, COLUMN, etc.).",
				Computed:    true,
			},
			"connection_id": schema.StringAttribute{
				Description: "The ID of the connection this monitor belongs to.",
				Computed:    true,
			},
			"monitor_tags": schema.ListAttribute{
				Description: "List of tags associated with the monitor.",
				Computed:    true,
				ElementType: types.StringType,
			},

			// Config fields (flattened)
			"config_custom_sql": schema.StringAttribute{
				Description: "Custom SQL query for the monitor.",
				Computed:    true,
			},
			"config_custom_metric_unit_type": schema.StringAttribute{
				Description: "Unit type for custom metrics.",
				Computed:    true,
			},
			"config_incremental_clause": schema.StringAttribute{
				Description: "Incremental clause for queries.",
				Computed:    true,
			},
			"config_custom_where_clause": schema.StringAttribute{
				Description: "Custom WHERE clause for queries.",
				Computed:    true,
			},
			"config_group_by_columns": schema.ListAttribute{
				Description: "Columns to group by.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"config_time_zone": schema.StringAttribute{
				Description: "The timezone configured for this monitor.",
				Computed:    true,
			},

			// Config.AlertRule fields (flattened)
			"config_alert_rule_num_failures_before_alert": schema.Int64Attribute{
				Description: "Number of failures before an alert is triggered.",
				Computed:    true,
			},
			"config_alert_rule_sensitivity": schema.Float64Attribute{
				Description: "The sensitivity of the alert rule.",
				Computed:    true,
			},
			"config_alert_rule_monitor_type_override": schema.StringAttribute{
				Description: "Override for monitor type in alert rule.",
				Computed:    true,
			},
			"config_alert_rule_model_class_type": schema.StringAttribute{
				Description: "ML model class type for alert rule.",
				Computed:    true,
			},
			"config_alert_rule_model_bounds_override": schema.StringAttribute{
				Description: "Override for model bounds in alert rule.",
				Computed:    true,
			},
			"config_alert_rule_min_lower_bound_size": schema.Float64Attribute{
				Description: "Minimum lower bound size for alert rule.",
				Computed:    true,
			},
			"config_alert_rule_min_upper_bound_size": schema.Float64Attribute{
				Description: "Minimum upper bound size for alert rule.",
				Computed:    true,
			},
			"config_alert_rule_type": schema.StringAttribute{
				Description: "The alert rule type (e.g., ANOMALY, THRESHOLD).",
				Computed:    true,
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *monitorDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *monitorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state monitorDataSourceModel

	// Read the ID from the configuration
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading monitor data source", map[string]any{
		"id": state.ID.ValueString(),
	})

	// Get the monitor from the API
	monitor, err := d.client.GetMonitor(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Metaplane Monitor",
			err.Error(),
		)
		return
	}

	// Map response body to model - Core fields
	state.ID = types.StringValue(monitor.ID)
	state.Type = types.StringValue(monitor.Type)
	state.ValueType = types.StringValue(monitor.ValueType)
	state.CronTab = types.StringValue(monitor.CronTab)
	state.Name = types.StringValue(monitor.Name)
	state.IsEnabled = types.BoolValue(monitor.IsEnabled)
	state.CreatedAt = types.StringValue(monitor.CreatedAt)
	state.UpdatedAt = types.StringValue(monitor.UpdatedAt)
	state.AbsolutePath = types.StringValue(monitor.AbsolutePath)
	state.EntityType = types.StringValue(monitor.EntityType)
	state.ConnectionID = types.StringValue(monitor.ConnectionID)

	// Handle nullable string fields
	if monitor.GenericObjectSubtype != nil {
		state.GenericObjectSubtype = types.StringValue(*monitor.GenericObjectSubtype)
	} else {
		state.GenericObjectSubtype = types.StringNull()
	}

	if monitor.Description != nil {
		state.Description = types.StringValue(*monitor.Description)
	} else {
		state.Description = types.StringNull()
	}

	// Handle monitor_tags list
	monitorTagsList, diags := types.ListValueFrom(ctx, types.StringType, monitor.MonitorTags)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.MonitorTags = monitorTagsList

	// Map config fields
	state.ConfigTimeZone = types.StringValue(monitor.Config.TimeZone)

	if monitor.Config.CustomSql != nil {
		state.ConfigCustomSql = types.StringValue(*monitor.Config.CustomSql)
	} else {
		state.ConfigCustomSql = types.StringNull()
	}

	if monitor.Config.CustomMetricUnitType != nil {
		state.ConfigCustomMetricUnitType = types.StringValue(*monitor.Config.CustomMetricUnitType)
	} else {
		state.ConfigCustomMetricUnitType = types.StringNull()
	}

	if monitor.Config.IncrementalClause != nil {
		// Serialize incrementalClause to JSON string for data source
		incrementalJSON, err := json.Marshal(monitor.Config.IncrementalClause)
		if err != nil {
			state.ConfigIncrementalClause = types.StringNull()
		} else {
			state.ConfigIncrementalClause = types.StringValue(string(incrementalJSON))
		}
	} else {
		state.ConfigIncrementalClause = types.StringNull()
	}

	if monitor.Config.CustomWhereClause != nil {
		state.ConfigCustomWhereClause = types.StringValue(*monitor.Config.CustomWhereClause)
	} else {
		state.ConfigCustomWhereClause = types.StringNull()
	}

	// Handle group_by_columns list
	groupByColumnsList, diags := types.ListValueFrom(ctx, types.StringType, monitor.Config.GroupByColumns)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.ConfigGroupByColumns = groupByColumnsList

	// Map config.alertRule fields
	state.ConfigAlertRuleNumFailuresBeforeAlert = types.Int64Value(int64(monitor.Config.AlertRule.NumFailuresBeforeAlert))
	state.ConfigAlertRuleSensitivity = types.Float64Value(monitor.Config.AlertRule.Sensitivity)
	state.ConfigAlertRuleType = types.StringValue(monitor.Config.AlertRule.Type)

	if monitor.Config.AlertRule.MonitorTypeOverride != nil {
		state.ConfigAlertRuleMonitorTypeOverride = types.StringValue(*monitor.Config.AlertRule.MonitorTypeOverride)
	} else {
		state.ConfigAlertRuleMonitorTypeOverride = types.StringNull()
	}

	if monitor.Config.AlertRule.ModelClassType != nil {
		state.ConfigAlertRuleModelClassType = types.StringValue(*monitor.Config.AlertRule.ModelClassType)
	} else {
		state.ConfigAlertRuleModelClassType = types.StringNull()
	}

	if monitor.Config.AlertRule.ModelBoundsOverride != nil {
		state.ConfigAlertRuleModelBoundsOverride = types.StringValue(*monitor.Config.AlertRule.ModelBoundsOverride)
	} else {
		state.ConfigAlertRuleModelBoundsOverride = types.StringNull()
	}

	if monitor.Config.AlertRule.MinLowerBoundSize != nil {
		state.ConfigAlertRuleMinLowerBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinLowerBoundSize)
	} else {
		state.ConfigAlertRuleMinLowerBoundSize = types.Float64Null()
	}

	if monitor.Config.AlertRule.MinUpperBoundSize != nil {
		state.ConfigAlertRuleMinUpperBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinUpperBoundSize)
	} else {
		state.ConfigAlertRuleMinUpperBoundSize = types.Float64Null()
	}

	tflog.Debug(ctx, "Successfully read monitor data source", map[string]any{
		"id": monitor.ID,
	})

	// Set state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
