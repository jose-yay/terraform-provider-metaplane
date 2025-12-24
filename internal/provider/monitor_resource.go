
package provider

import (
	"context"
	"fmt"
	"time"

	"terraform-provider-metaplane/internal/client"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &monitorResource{}
	_ resource.ResourceWithConfigure   = &monitorResource{}
	_ resource.ResourceWithImportState = &monitorResource{}
)

// NewMonitorResource is a helper function to simplify the provider implementation.
func NewMonitorResource() resource.Resource {
	return &monitorResource{}
}

// monitorResource is the resource implementation.
type monitorResource struct {
	client *client.MetaplaneClient
}

// monitorResourceModel maps the resource schema data.
type monitorResourceModel struct {
	// Computed fields
	ID          types.String `tfsdk:"id"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	LastUpdated types.String `tfsdk:"last_updated"`

	// Required fields (6)
	Name               types.String `tfsdk:"name"`
	Type               types.String `tfsdk:"type"`
	AbsolutePathString types.String `tfsdk:"absolute_path_string"`
	ConnectionID       types.String `tfsdk:"connection_id"`
	EntityType         types.String `tfsdk:"entity_type"`
	CronTab            types.String `tfsdk:"cron_tab"`

	// Optional fields (2)
	Description types.String `tfsdk:"description"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`

	// Config fields - basic (5)
	ConfigTimeZone             types.String `tfsdk:"config_time_zone"`
	ConfigCustomSql            types.String `tfsdk:"config_custom_sql"`
	ConfigCustomMetricUnitType types.String `tfsdk:"config_custom_metric_unit_type"`
	ConfigCustomWhereClause    types.String `tfsdk:"config_custom_where_clause"`
	ConfigGroupByColumns       types.List   `tfsdk:"config_group_by_columns"`

	// Config fields - incremental clause (4)
	ConfigIncrementalClauseColumnName      types.String `tfsdk:"config_incremental_clause_column_name"`
	ConfigIncrementalClauseDurationDays    types.Int64  `tfsdk:"config_incremental_clause_duration_days"`
	ConfigIncrementalClauseDurationHours   types.Int64  `tfsdk:"config_incremental_clause_duration_hours"`
	ConfigIncrementalClauseDurationMinutes types.Int64  `tfsdk:"config_incremental_clause_duration_minutes"`

	// Config fields - alert rule (8)
	ConfigAlertRuleType                   types.String  `tfsdk:"config_alert_rule_type"`
	ConfigAlertRuleSensitivity            types.Float64 `tfsdk:"config_alert_rule_sensitivity"`
	ConfigAlertRuleNumFailuresBeforeAlert types.Int64   `tfsdk:"config_alert_rule_num_failures_before_alert"`
	ConfigAlertRuleMonitorTypeOverride    types.String  `tfsdk:"config_alert_rule_monitor_type_override"`
	ConfigAlertRuleModelClassType         types.String  `tfsdk:"config_alert_rule_model_class_type"`
	ConfigAlertRuleModelBoundsOverride    types.String  `tfsdk:"config_alert_rule_model_bounds_override"`
	ConfigAlertRuleMinLowerBoundSize      types.Float64 `tfsdk:"config_alert_rule_min_lower_bound_size"`
	ConfigAlertRuleMinUpperBoundSize      types.Float64 `tfsdk:"config_alert_rule_min_upper_bound_size"`
}

// Metadata returns the resource type name.
func (r *monitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

// Schema defines the schema for the resource.
func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Metaplane monitor. Monitors track data quality metrics for tables and columns in your data warehouse.",
		Attributes: map[string]schema.Attribute{
			// Computed fields
			"id": schema.StringAttribute{
				Description: "The unique identifier of the monitor (UUID format).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the monitor was created (ISO 8601 format).",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the monitor was last updated by Metaplane (ISO 8601 format).",
				Computed:    true,
			},
			"last_updated": schema.StringAttribute{
				Description: "Timestamp when the monitor was last updated by Terraform (RFC3339 format).",
				Computed:    true,
			},

			// Required fields
			"name": schema.StringAttribute{
				Description: "The name of the monitor. This is a user-defined label for identifying the monitor.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the monitor. Valid values: ROW_COUNT, COLUMN_COUNT, CARDINALITY, UNIQUENESS, NULLNESS, PERCENT_ZERO, PERCENT_NEGATIVE, MIN, MAX, MEAN, STDDEV, FRESHNESS, CUSTOM, PUSH, SUM, DURATION, GENERIC_OBJECT. NOTE: This field cannot be changed after creation - changing it will force resource replacement.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						"ROW_COUNT", "COLUMN_COUNT", "CARDINALITY", "UNIQUENESS", "NULLNESS",
						"PERCENT_ZERO", "PERCENT_NEGATIVE", "MIN", "MAX", "MEAN", "STDDEV",
						"FRESHNESS", "CUSTOM", "PUSH", "SUM", "DURATION", "GENERIC_OBJECT",
					),
				},
			},
			"absolute_path_string": schema.StringAttribute{
				Description: "The full path to the database object being monitored. Format: 'DATABASE.SCHEMA.TABLE' for table monitors, or 'DATABASE.SCHEMA.TABLE.COLUMN' for column monitors. Example: 'SANDBOX.BI_SANDBOX.USERS' or 'SANDBOX.BI_SANDBOX.USERS.EMAIL'. IMPORTANT: You MUST use UPPERCASE for this field. The Metaplane API normalizes paths to uppercase. If you use lowercase (e.g., 'my_db.schema.table'), Terraform will detect a case mismatch between your config and the API's returned uppercase value, which will trigger resource replacement on every apply. Always use UPPERCASE to avoid this issue. This field cannot be changed after creation - any change will force resource replacement.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"connection_id": schema.StringAttribute{
				Description: "The UUID of the connection (data warehouse) this monitor belongs to. You can find connection IDs in the Metaplane UI under Settings > Connections. NOTE: This field cannot be changed after creation - changing it will force resource replacement.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"entity_type": schema.StringAttribute{
				Description: "The type of database object being monitored. Valid values: TABLE, COLUMN, DATABASE, SCHEMA. NOTE: This field cannot be changed after creation - changing it will force resource replacement.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("TABLE", "COLUMN", "DATABASE", "SCHEMA"),
				},
			},
			"cron_tab": schema.StringAttribute{
				Description: "Cron expression defining the monitor's run schedule. Examples: '0 0 * * *' (daily at midnight), '0 */6 * * *' (every 6 hours), '0 */4 * * *' (every 4 hours). Use standard cron syntax with 5 fields (minute hour day month weekday).",
				Required:    true,
			},

			// Optional fields
			"description": schema.StringAttribute{
				Description: "Optional description of the monitor. Use this to document the purpose and context of the monitor.",
				Optional:    true,
			},
			"is_enabled": schema.BoolAttribute{
				Description: "Whether the monitor is enabled and actively running. Defaults to true if not specified.",
				Optional:    true,
				Computed:    true,
			},

			// Config fields - basic
			"config_time_zone": schema.StringAttribute{
				Description: "Timezone for the monitor's schedule. Use IANA timezone names like 'America/New_York', 'UTC', 'Europe/London', etc. If not specified, uses UTC.",
				Optional:    true,
			},
			"config_custom_sql": schema.StringAttribute{
				Description: "Custom SQL query for CUSTOM type monitors. This field is only used when type is 'CUSTOM'. For other monitor types, this field is ignored by the API.",
				Optional:    true,
			},
			"config_custom_metric_unit_type": schema.StringAttribute{
				Description: "Unit type for custom metrics. Valid values: INT, FLOAT, PERCENT, SECOND, BYTE, MILLISECOND. This field is only used when type is 'CUSTOM'.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("INT", "FLOAT", "PERCENT", "SECOND", "BYTE", "MILLISECOND"),
				},
			},
			"config_custom_where_clause": schema.StringAttribute{
				Description: "Custom WHERE clause to filter the data being monitored. Example: \"status = 'active'\" or \"created_at > '2024-01-01'\". Do not include the 'WHERE' keyword.",
				Optional:    true,
			},
			"config_group_by_columns": schema.ListAttribute{
				Description: "List of column names to group by when calculating the monitor metric. This allows you to segment the monitor by different dimensions. Example: [\"region\", \"product_type\"].",
				Optional:    true,
				ElementType: types.StringType,
			},

			// Config fields - incremental clause
			"config_incremental_clause_column_name": schema.StringAttribute{
				Description: "Column name to use for incremental processing. This is typically a timestamp column like 'created_at' or 'updated_at'. When specified, the monitor will only look at data within the time window defined by the duration fields.",
				Optional:    true,
			},
			"config_incremental_clause_duration_days": schema.Int64Attribute{
				Description: "Number of days to look back for incremental processing. Used with config_incremental_clause_column_name to define a rolling time window. Example: 7 means look at the last 7 days of data.",
				Optional:    true,
			},
			"config_incremental_clause_duration_hours": schema.Int64Attribute{
				Description: "Number of hours to look back for incremental processing. Combines with days and minutes to define the total time window.",
				Optional:    true,
			},
			"config_incremental_clause_duration_minutes": schema.Int64Attribute{
				Description: "Number of minutes to look back for incremental processing. Combines with days and hours to define the total time window.",
				Optional:    true,
			},

			// Config fields - alert rule
			"config_alert_rule_type": schema.StringAttribute{
				Description: "The type of alert rule. Valid values: ANOMALY (use ML to detect anomalies), MANUAL (use fixed thresholds). Defaults to ANOMALY if not specified.",
				Optional:    true,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("ANOMALY", "MANUAL"),
				},
			},
			"config_alert_rule_sensitivity": schema.Float64Attribute{
				Description: "Sensitivity of the anomaly detection algorithm. Valid range: 0.3 to 6.0. Lower values (e.g., 0.3-2.0) trigger alerts more easily. Higher values (e.g., 4.0-6.0) require stronger anomalies. Default is 3.0.",
				Optional:    true,
				Computed:    true,
				Validators: []validator.Float64{
					float64validator.Between(0.3, 6.0),
				},
			},
			"config_alert_rule_num_failures_before_alert": schema.Int64Attribute{
				Description: "Number of consecutive failures required before triggering an alert. For example, setting this to 2 means the monitor must fail twice in a row before alerting. This helps reduce false positives.",
				Optional:    true,
			},
			"config_alert_rule_monitor_type_override": schema.StringAttribute{
				Description: "Override the monitor type for alerting purposes. Valid values are the same as the 'type' field. This allows you to use a different anomaly detection model than the monitor's actual type.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						"ROW_COUNT", "COLUMN_COUNT", "CARDINALITY", "UNIQUENESS", "NULLNESS",
						"PERCENT_ZERO", "PERCENT_NEGATIVE", "MIN", "MAX", "MEAN", "STDDEV",
						"FRESHNESS", "CUSTOM", "PUSH", "SUM", "DURATION", "GENERIC_OBJECT",
					),
				},
			},
			"config_alert_rule_model_class_type": schema.StringAttribute{
				Description: "Machine learning model class type for anomaly detection. Valid values: STATIONARY (for metrics that stay roughly constant), NONE (disable ML model). If not specified, Metaplane will automatically choose the appropriate model.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("STATIONARY", "NONE"),
				},
			},
			"config_alert_rule_model_bounds_override": schema.StringAttribute{
				Description: "Override the alert bounds direction. Valid values: UPPER_ONLY (alert only on values above expected range), LOWER_ONLY (alert only on values below expected range). If not specified, alerts on both upper and lower bound violations.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("UPPER_ONLY", "LOWER_ONLY"),
				},
			},
			"config_alert_rule_min_lower_bound_size": schema.Float64Attribute{
				Description: "Minimum size for the lower bound of the expected range. This sets a floor on how low the lower bound can go, preventing alerts on small decreases that might be acceptable.",
				Optional:    true,
			},
			"config_alert_rule_min_upper_bound_size": schema.Float64Attribute{
				Description: "Minimum size for the upper bound of the expected range. This sets a floor on how low the upper bound can go, ensuring alerts are triggered when values are significantly high.",
				Optional:    true,
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *monitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.MetaplaneClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.MetaplaneClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

// Create creates the resource and sets the initial Terraform state.
func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorResourceModel

	// Read the plan data
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating monitor resource", map[string]any{
		"name": plan.Name.ValueString(),
		"type": plan.Type.ValueString(),
	})

	// Build the CreateMonitorRequest from the plan
	createReq := client.CreateMonitorRequest{
		Name:               plan.Name.ValueString(),
		Type:               plan.Type.ValueString(),
		AbsolutePathString: plan.AbsolutePathString.ValueString(),
		ConnectionID:       plan.ConnectionID.ValueString(),
		EntityType:         plan.EntityType.ValueString(),
		CronTab:            plan.CronTab.ValueString(),
	}

	// Add optional description
	if !plan.Description.IsNull() {
		desc := plan.Description.ValueString()
		createReq.Description = &desc
	}

	// Build the config object
	config := client.MonitorConfigRequest{}

	// Basic config fields
	if !plan.ConfigTimeZone.IsNull() {
		tz := plan.ConfigTimeZone.ValueString()
		config.TimeZone = &tz
	}
	if !plan.ConfigCustomSql.IsNull() {
		sql := plan.ConfigCustomSql.ValueString()
		config.CustomSql = &sql
	}
	if !plan.ConfigCustomMetricUnitType.IsNull() {
		unit := plan.ConfigCustomMetricUnitType.ValueString()
		config.CustomMetricUnitType = &unit
	}
	if !plan.ConfigCustomWhereClause.IsNull() {
		where := plan.ConfigCustomWhereClause.ValueString()
		config.CustomWhereClause = &where
	}
	if !plan.ConfigGroupByColumns.IsNull() {
		var groupBy []string
		diags := plan.ConfigGroupByColumns.ElementsAs(ctx, &groupBy, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		config.GroupByColumns = groupBy
	}

	// Incremental clause
	if !plan.ConfigIncrementalClauseColumnName.IsNull() {
		incremental := &client.IncrementalClause{
			ColumnName: plan.ConfigIncrementalClauseColumnName.ValueString(),
			Duration: client.Duration{
				Days:    int(plan.ConfigIncrementalClauseDurationDays.ValueInt64()),
				Hours:   int(plan.ConfigIncrementalClauseDurationHours.ValueInt64()),
				Minutes: int(plan.ConfigIncrementalClauseDurationMinutes.ValueInt64()),
			},
		}
		config.IncrementalClause = incremental
	}

	// Alert rule - always include with at minimum the type and sensitivity
	// If not specified in plan, use API defaults
	var alertRule *client.AlertRuleRequest
	hasAlertRule := false

	tempAlertRule := client.AlertRuleRequest{}

	// Type: use plan value if specified, otherwise use API default "ANOMALY"
	if !plan.ConfigAlertRuleType.IsNull() && !plan.ConfigAlertRuleType.IsUnknown() {
		arType := plan.ConfigAlertRuleType.ValueString()
		tempAlertRule.Type = &arType
		hasAlertRule = true
	} else {
		// Use API default (when not specified or unknown)
		defaultType := "ANOMALY"
		tempAlertRule.Type = &defaultType
		hasAlertRule = true
	}

	// Sensitivity: use plan value if specified, otherwise use API default 3.0
	if !plan.ConfigAlertRuleSensitivity.IsNull() && !plan.ConfigAlertRuleSensitivity.IsUnknown() {
		sens := plan.ConfigAlertRuleSensitivity.ValueFloat64()
		tempAlertRule.Sensitivity = &sens
		hasAlertRule = true
	} else {
		// Use API default (when not specified or unknown)
		defaultSens := 3.0
		tempAlertRule.Sensitivity = &defaultSens
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleNumFailuresBeforeAlert.IsNull() {
		num := int(plan.ConfigAlertRuleNumFailuresBeforeAlert.ValueInt64())
		tempAlertRule.NumFailuresBeforeAlert = &num
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMonitorTypeOverride.IsNull() {
		override := plan.ConfigAlertRuleMonitorTypeOverride.ValueString()
		tempAlertRule.MonitorTypeOverride = &override
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleModelClassType.IsNull() {
		model := plan.ConfigAlertRuleModelClassType.ValueString()
		tempAlertRule.ModelClassType = &model
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleModelBoundsOverride.IsNull() {
		bounds := plan.ConfigAlertRuleModelBoundsOverride.ValueString()
		tempAlertRule.ModelBoundsOverride = &bounds
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMinLowerBoundSize.IsNull() {
		minLower := plan.ConfigAlertRuleMinLowerBoundSize.ValueFloat64()
		tempAlertRule.MinLowerBoundSize = &minLower
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMinUpperBoundSize.IsNull() {
		minUpper := plan.ConfigAlertRuleMinUpperBoundSize.ValueFloat64()
		tempAlertRule.MinUpperBoundSize = &minUpper
		hasAlertRule = true
	}

	if hasAlertRule {
		alertRule = &tempAlertRule
	}

	config.AlertRule = alertRule

	createReq.Config = &config

	// Call the API to create the monitor
	monitor, err := r.client.CreateMonitor(ctx, &createReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Metaplane Monitor",
			"Could not create monitor, unexpected error: "+err.Error(),
		)
		return
	}

	tflog.Debug(ctx, "Successfully created monitor", map[string]any{
		"id": monitor.ID,
	})

	// Map response to state
	plan.ID = types.StringValue(monitor.ID)
	plan.CreatedAt = types.StringValue(monitor.CreatedAt)
	plan.UpdatedAt = types.StringValue(monitor.UpdatedAt)
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC3339))

	// Handle computed fields from API response
	if monitor.Description != nil {
		plan.Description = types.StringValue(*monitor.Description)
	}
	plan.IsEnabled = types.BoolValue(monitor.IsEnabled)

	// Update absolute_path_string with API's normalized (uppercase) value
	plan.AbsolutePathString = types.StringValue(monitor.AbsolutePath)

	// Handle config fields from response
	if monitor.Config.TimeZone != "" {
		plan.ConfigTimeZone = types.StringValue(monitor.Config.TimeZone)
	}

	// Handle alert rule fields from response (always populated by API with defaults)
	plan.ConfigAlertRuleType = types.StringValue(monitor.Config.AlertRule.Type)
	plan.ConfigAlertRuleSensitivity = types.Float64Value(monitor.Config.AlertRule.Sensitivity)

	// Save to state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorResourceModel

	// Read the current state
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading monitor resource", map[string]any{
		"id": state.ID.ValueString(),
	})

	// Get the monitor from the API
	monitor, err := r.client.GetMonitor(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Metaplane Monitor",
			"Could not read monitor ID "+state.ID.ValueString()+": "+err.Error(),
		)
		return
	}

	// Update state with values from API response
	state.Name = types.StringValue(monitor.Name)
	state.Type = types.StringValue(monitor.Type)
	state.AbsolutePathString = types.StringValue(monitor.AbsolutePath)
	state.ConnectionID = types.StringValue(monitor.ConnectionID)
	state.EntityType = types.StringValue(monitor.EntityType)
	state.CronTab = types.StringValue(monitor.CronTab)
	state.CreatedAt = types.StringValue(monitor.CreatedAt)
	state.UpdatedAt = types.StringValue(monitor.UpdatedAt)
	state.IsEnabled = types.BoolValue(monitor.IsEnabled)

	// Handle nullable description
	if monitor.Description != nil {
		state.Description = types.StringValue(*monitor.Description)
	} else {
		state.Description = types.StringNull()
	}

	// Update config fields
	if monitor.Config.TimeZone != "" {
		state.ConfigTimeZone = types.StringValue(monitor.Config.TimeZone)
	}
	if monitor.Config.CustomSql != nil {
		state.ConfigCustomSql = types.StringValue(*monitor.Config.CustomSql)
	}
	if monitor.Config.CustomMetricUnitType != nil {
		state.ConfigCustomMetricUnitType = types.StringValue(*monitor.Config.CustomMetricUnitType)
	}
	if monitor.Config.CustomWhereClause != nil {
		state.ConfigCustomWhereClause = types.StringValue(*monitor.Config.CustomWhereClause)
	}

	// Handle group by columns
	if len(monitor.Config.GroupByColumns) > 0 {
		groupByList, diags := types.ListValueFrom(ctx, types.StringType, monitor.Config.GroupByColumns)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.ConfigGroupByColumns = groupByList
	}

	// Handle incremental clause
	if monitor.Config.IncrementalClause != nil {
		state.ConfigIncrementalClauseColumnName = types.StringValue(monitor.Config.IncrementalClause.ColumnName)
		state.ConfigIncrementalClauseDurationDays = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Days))
		state.ConfigIncrementalClauseDurationHours = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Hours))
		state.ConfigIncrementalClauseDurationMinutes = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Minutes))
	}

	// Handle alert rule fields
	state.ConfigAlertRuleSensitivity = types.Float64Value(monitor.Config.AlertRule.Sensitivity)
	state.ConfigAlertRuleType = types.StringValue(monitor.Config.AlertRule.Type)

	if monitor.Config.AlertRule.NumFailuresBeforeAlert != 0 {
		state.ConfigAlertRuleNumFailuresBeforeAlert = types.Int64Value(int64(monitor.Config.AlertRule.NumFailuresBeforeAlert))
	}
	if monitor.Config.AlertRule.MonitorTypeOverride != nil {
		state.ConfigAlertRuleMonitorTypeOverride = types.StringValue(*monitor.Config.AlertRule.MonitorTypeOverride)
	}
	if monitor.Config.AlertRule.ModelClassType != nil {
		state.ConfigAlertRuleModelClassType = types.StringValue(*monitor.Config.AlertRule.ModelClassType)
	}
	if monitor.Config.AlertRule.ModelBoundsOverride != nil {
		state.ConfigAlertRuleModelBoundsOverride = types.StringValue(*monitor.Config.AlertRule.ModelBoundsOverride)
	}
	if monitor.Config.AlertRule.MinLowerBoundSize != nil {
		state.ConfigAlertRuleMinLowerBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinLowerBoundSize)
	}
	if monitor.Config.AlertRule.MinUpperBoundSize != nil {
		state.ConfigAlertRuleMinUpperBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinUpperBoundSize)
	}

	tflog.Debug(ctx, "Successfully read monitor resource", map[string]any{
		"id": monitor.ID,
	})

	// Save updated state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan monitorResourceModel

	// Read the plan data
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating monitor resource", map[string]any{
		"id":   plan.ID.ValueString(),
		"name": plan.Name.ValueString(),
	})

	// Build the UpdateMonitorRequest from the plan
	// Note: Metaplane API requires full configuration, same structure as Create
	updateReq := client.CreateMonitorRequest{
		Name:               plan.Name.ValueString(),
		Type:               plan.Type.ValueString(),
		AbsolutePathString: plan.AbsolutePathString.ValueString(),
		ConnectionID:       plan.ConnectionID.ValueString(),
		EntityType:         plan.EntityType.ValueString(),
		CronTab:            plan.CronTab.ValueString(),
	}

	// Add optional description
	if !plan.Description.IsNull() {
		desc := plan.Description.ValueString()
		updateReq.Description = &desc
	}

	// Build the config object (same logic as Create)
	config := client.MonitorConfigRequest{}

	// Basic config fields
	if !plan.ConfigTimeZone.IsNull() {
		tz := plan.ConfigTimeZone.ValueString()
		config.TimeZone = &tz
	}
	if !plan.ConfigCustomSql.IsNull() {
		sql := plan.ConfigCustomSql.ValueString()
		config.CustomSql = &sql
	}
	if !plan.ConfigCustomMetricUnitType.IsNull() {
		unit := plan.ConfigCustomMetricUnitType.ValueString()
		config.CustomMetricUnitType = &unit
	}
	if !plan.ConfigCustomWhereClause.IsNull() {
		where := plan.ConfigCustomWhereClause.ValueString()
		config.CustomWhereClause = &where
	}
	if !plan.ConfigGroupByColumns.IsNull() {
		var groupBy []string
		diags := plan.ConfigGroupByColumns.ElementsAs(ctx, &groupBy, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		config.GroupByColumns = groupBy
	}

	// Incremental clause
	if !plan.ConfigIncrementalClauseColumnName.IsNull() {
		incremental := &client.IncrementalClause{
			ColumnName: plan.ConfigIncrementalClauseColumnName.ValueString(),
			Duration: client.Duration{
				Days:    int(plan.ConfigIncrementalClauseDurationDays.ValueInt64()),
				Hours:   int(plan.ConfigIncrementalClauseDurationHours.ValueInt64()),
				Minutes: int(plan.ConfigIncrementalClauseDurationMinutes.ValueInt64()),
			},
		}
		config.IncrementalClause = incremental
	}

	// Alert rule - always include with at minimum the type and sensitivity
	// If not specified in plan, use API defaults
	var alertRule *client.AlertRuleRequest
	hasAlertRule := false

	tempAlertRule := client.AlertRuleRequest{}

	// Type: use plan value if specified, otherwise use API default "ANOMALY"
	if !plan.ConfigAlertRuleType.IsNull() && !plan.ConfigAlertRuleType.IsUnknown() {
		arType := plan.ConfigAlertRuleType.ValueString()
		tempAlertRule.Type = &arType
		hasAlertRule = true
	} else {
		// Use API default (when not specified or unknown)
		defaultType := "ANOMALY"
		tempAlertRule.Type = &defaultType
		hasAlertRule = true
	}

	// Sensitivity: use plan value if specified, otherwise use API default 3.0
	if !plan.ConfigAlertRuleSensitivity.IsNull() && !plan.ConfigAlertRuleSensitivity.IsUnknown() {
		sens := plan.ConfigAlertRuleSensitivity.ValueFloat64()
		tempAlertRule.Sensitivity = &sens
		hasAlertRule = true
	} else {
		// Use API default (when not specified or unknown)
		defaultSens := 3.0
		tempAlertRule.Sensitivity = &defaultSens
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleNumFailuresBeforeAlert.IsNull() {
		num := int(plan.ConfigAlertRuleNumFailuresBeforeAlert.ValueInt64())
		tempAlertRule.NumFailuresBeforeAlert = &num
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMonitorTypeOverride.IsNull() {
		override := plan.ConfigAlertRuleMonitorTypeOverride.ValueString()
		tempAlertRule.MonitorTypeOverride = &override
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleModelClassType.IsNull() {
		model := plan.ConfigAlertRuleModelClassType.ValueString()
		tempAlertRule.ModelClassType = &model
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleModelBoundsOverride.IsNull() {
		bounds := plan.ConfigAlertRuleModelBoundsOverride.ValueString()
		tempAlertRule.ModelBoundsOverride = &bounds
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMinLowerBoundSize.IsNull() {
		minLower := plan.ConfigAlertRuleMinLowerBoundSize.ValueFloat64()
		tempAlertRule.MinLowerBoundSize = &minLower
		hasAlertRule = true
	}
	if !plan.ConfigAlertRuleMinUpperBoundSize.IsNull() {
		minUpper := plan.ConfigAlertRuleMinUpperBoundSize.ValueFloat64()
		tempAlertRule.MinUpperBoundSize = &minUpper
		hasAlertRule = true
	}

	if hasAlertRule {
		alertRule = &tempAlertRule
	}

	config.AlertRule = alertRule
	updateReq.Config = &config

	// Call the API to update the monitor
	monitor, err := r.client.UpdateMonitor(ctx, plan.ID.ValueString(), &updateReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Metaplane Monitor",
			"Could not update monitor ID "+plan.ID.ValueString()+", unexpected error: "+err.Error(),
		)
		return
	}

	tflog.Debug(ctx, "Successfully updated monitor", map[string]any{
		"id": monitor.ID,
	})

	// Update last_updated timestamp
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC3339))

	// Update state with ALL values from API response to ensure consistency
	plan.CreatedAt = types.StringValue(monitor.CreatedAt)
	plan.UpdatedAt = types.StringValue(monitor.UpdatedAt)
	plan.IsEnabled = types.BoolValue(monitor.IsEnabled)

	// Update absolute_path_string with API's normalized (uppercase) value
	// This prevents drift when user uses lowercase in config
	plan.AbsolutePathString = types.StringValue(monitor.AbsolutePath)

	// Handle nullable description
	if monitor.Description != nil {
		plan.Description = types.StringValue(*monitor.Description)
	} else {
		plan.Description = types.StringNull()
	}

	// Update config fields from response - handle all config fields
	if monitor.Config.TimeZone != "" {
		plan.ConfigTimeZone = types.StringValue(monitor.Config.TimeZone)
	} else {
		plan.ConfigTimeZone = types.StringNull()
	}
	if monitor.Config.CustomSql != nil {
		plan.ConfigCustomSql = types.StringValue(*monitor.Config.CustomSql)
	} else {
		plan.ConfigCustomSql = types.StringNull()
	}
	if monitor.Config.CustomMetricUnitType != nil {
		plan.ConfigCustomMetricUnitType = types.StringValue(*monitor.Config.CustomMetricUnitType)
	} else {
		plan.ConfigCustomMetricUnitType = types.StringNull()
	}
	if monitor.Config.CustomWhereClause != nil {
		plan.ConfigCustomWhereClause = types.StringValue(*monitor.Config.CustomWhereClause)
	} else {
		plan.ConfigCustomWhereClause = types.StringNull()
	}

	// Handle group by columns
	if len(monitor.Config.GroupByColumns) > 0 {
		groupByList, diags := types.ListValueFrom(ctx, types.StringType, monitor.Config.GroupByColumns)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		plan.ConfigGroupByColumns = groupByList
	} else {
		plan.ConfigGroupByColumns = types.ListNull(types.StringType)
	}

	// Handle incremental clause
	if monitor.Config.IncrementalClause != nil {
		plan.ConfigIncrementalClauseColumnName = types.StringValue(monitor.Config.IncrementalClause.ColumnName)
		plan.ConfigIncrementalClauseDurationDays = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Days))
		plan.ConfigIncrementalClauseDurationHours = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Hours))
		plan.ConfigIncrementalClauseDurationMinutes = types.Int64Value(int64(monitor.Config.IncrementalClause.Duration.Minutes))
	} else {
		plan.ConfigIncrementalClauseColumnName = types.StringNull()
		plan.ConfigIncrementalClauseDurationDays = types.Int64Null()
		plan.ConfigIncrementalClauseDurationHours = types.Int64Null()
		plan.ConfigIncrementalClauseDurationMinutes = types.Int64Null()
	}

	// Handle alert rule fields
	plan.ConfigAlertRuleSensitivity = types.Float64Value(monitor.Config.AlertRule.Sensitivity)
	plan.ConfigAlertRuleType = types.StringValue(monitor.Config.AlertRule.Type)

	if monitor.Config.AlertRule.NumFailuresBeforeAlert != 0 {
		plan.ConfigAlertRuleNumFailuresBeforeAlert = types.Int64Value(int64(monitor.Config.AlertRule.NumFailuresBeforeAlert))
	} else {
		plan.ConfigAlertRuleNumFailuresBeforeAlert = types.Int64Null()
	}
	if monitor.Config.AlertRule.MonitorTypeOverride != nil {
		plan.ConfigAlertRuleMonitorTypeOverride = types.StringValue(*monitor.Config.AlertRule.MonitorTypeOverride)
	} else {
		plan.ConfigAlertRuleMonitorTypeOverride = types.StringNull()
	}
	if monitor.Config.AlertRule.ModelClassType != nil {
		plan.ConfigAlertRuleModelClassType = types.StringValue(*monitor.Config.AlertRule.ModelClassType)
	} else {
		plan.ConfigAlertRuleModelClassType = types.StringNull()
	}
	if monitor.Config.AlertRule.ModelBoundsOverride != nil {
		plan.ConfigAlertRuleModelBoundsOverride = types.StringValue(*monitor.Config.AlertRule.ModelBoundsOverride)
	} else {
		plan.ConfigAlertRuleModelBoundsOverride = types.StringNull()
	}
	if monitor.Config.AlertRule.MinLowerBoundSize != nil {
		plan.ConfigAlertRuleMinLowerBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinLowerBoundSize)
	} else {
		plan.ConfigAlertRuleMinLowerBoundSize = types.Float64Null()
	}
	if monitor.Config.AlertRule.MinUpperBoundSize != nil {
		plan.ConfigAlertRuleMinUpperBoundSize = types.Float64Value(*monitor.Config.AlertRule.MinUpperBoundSize)
	} else {
		plan.ConfigAlertRuleMinUpperBoundSize = types.Float64Null()
	}

	// Save updated state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete disables the monitor and removes it from Terraform state.
// Note: The Metaplane API does not support deleting monitors. Instead, we disable
// the monitor by setting is_enabled = false. The monitor will remain in Metaplane
// but will stop running. Users can manually re-enable or delete in the Metaplane UI.
func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorResourceModel

	// Read the current state
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Disabling monitor (Metaplane API does not support deletion)", map[string]any{
		"id":   state.ID.ValueString(),
		"name": state.Name.ValueString(),
	})

	// Build update request from STATE (not plan) with is_enabled = false
	disableReq := client.CreateMonitorRequest{
		Name:               state.Name.ValueString(),
		Type:               state.Type.ValueString(),
		AbsolutePathString: state.AbsolutePathString.ValueString(),
		ConnectionID:       state.ConnectionID.ValueString(),
		EntityType:         state.EntityType.ValueString(),
		CronTab:            state.CronTab.ValueString(),
	}

	// Set is_enabled to false to disable the monitor
	isEnabled := false
	disableReq.IsEnabled = &isEnabled

	// Add optional description from state
	if !state.Description.IsNull() {
		desc := state.Description.ValueString()
		disableReq.Description = &desc
	}

	// Build config from state
	config := client.MonitorConfigRequest{}

	// Basic config fields from state
	if !state.ConfigTimeZone.IsNull() {
		tz := state.ConfigTimeZone.ValueString()
		config.TimeZone = &tz
	}
	if !state.ConfigCustomSql.IsNull() {
		sql := state.ConfigCustomSql.ValueString()
		config.CustomSql = &sql
	}
	if !state.ConfigCustomMetricUnitType.IsNull() {
		unit := state.ConfigCustomMetricUnitType.ValueString()
		config.CustomMetricUnitType = &unit
	}
	if !state.ConfigCustomWhereClause.IsNull() {
		where := state.ConfigCustomWhereClause.ValueString()
		config.CustomWhereClause = &where
	}
	if !state.ConfigGroupByColumns.IsNull() {
		var groupBy []string
		diags := state.ConfigGroupByColumns.ElementsAs(ctx, &groupBy, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		config.GroupByColumns = groupBy
	}

	// Incremental clause from state
	if !state.ConfigIncrementalClauseColumnName.IsNull() {
		incremental := &client.IncrementalClause{
			ColumnName: state.ConfigIncrementalClauseColumnName.ValueString(),
			Duration: client.Duration{
				Days:    int(state.ConfigIncrementalClauseDurationDays.ValueInt64()),
				Hours:   int(state.ConfigIncrementalClauseDurationHours.ValueInt64()),
				Minutes: int(state.ConfigIncrementalClauseDurationMinutes.ValueInt64()),
			},
		}
		config.IncrementalClause = incremental
	}

	// Alert rule from state
	var alertRule *client.AlertRuleRequest
	if !state.ConfigAlertRuleType.IsNull() {
		tempAlertRule := client.AlertRuleRequest{}

		arType := state.ConfigAlertRuleType.ValueString()
		tempAlertRule.Type = &arType

		sens := state.ConfigAlertRuleSensitivity.ValueFloat64()
		tempAlertRule.Sensitivity = &sens

		if !state.ConfigAlertRuleNumFailuresBeforeAlert.IsNull() {
			num := int(state.ConfigAlertRuleNumFailuresBeforeAlert.ValueInt64())
			tempAlertRule.NumFailuresBeforeAlert = &num
		}
		if !state.ConfigAlertRuleMonitorTypeOverride.IsNull() {
			override := state.ConfigAlertRuleMonitorTypeOverride.ValueString()
			tempAlertRule.MonitorTypeOverride = &override
		}
		if !state.ConfigAlertRuleModelClassType.IsNull() {
			model := state.ConfigAlertRuleModelClassType.ValueString()
			tempAlertRule.ModelClassType = &model
		}
		if !state.ConfigAlertRuleModelBoundsOverride.IsNull() {
			bounds := state.ConfigAlertRuleModelBoundsOverride.ValueString()
			tempAlertRule.ModelBoundsOverride = &bounds
		}
		if !state.ConfigAlertRuleMinLowerBoundSize.IsNull() {
			minLower := state.ConfigAlertRuleMinLowerBoundSize.ValueFloat64()
			tempAlertRule.MinLowerBoundSize = &minLower
		}
		if !state.ConfigAlertRuleMinUpperBoundSize.IsNull() {
			minUpper := state.ConfigAlertRuleMinUpperBoundSize.ValueFloat64()
			tempAlertRule.MinUpperBoundSize = &minUpper
		}

		alertRule = &tempAlertRule
	}

	config.AlertRule = alertRule
	disableReq.Config = &config

	// Call the API to disable the monitor (using UpdateMonitor since DELETE not supported)
	_, err := r.client.UpdateMonitor(ctx, state.ID.ValueString(), &disableReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Disabling Metaplane Monitor",
			"Could not disable monitor ID "+state.ID.ValueString()+" (Metaplane does not support deletion, only disabling). Unexpected error: "+err.Error(),
		)
		return
	}

	tflog.Info(ctx, "Successfully disabled monitor - removed from Terraform state", map[string]any{
		"id": state.ID.ValueString(),
	})

	// State is automatically removed by the framework when Delete() returns successfully
}

// ImportState imports an existing resource by ID.
func (r *monitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Retrieve import ID and save to id attribute
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
