# Create a minimal FRESHNESS monitor
resource "metaplane_monitor" "example" {
  name                 = "my_freshness_monitor"
  type                 = "FRESHNESS"
  absolute_path_string = "DATABASE.SCHEMA.TABLE"
  connection_id        = "your-connection-uuid"
  entity_type          = "TABLE"
  cron_tab             = "0 */6 * * *"
}

# Create a comprehensive ROW_COUNT monitor with all options
resource "metaplane_monitor" "comprehensive" {
  name                 = "my_row_count_monitor"
  type                 = "ROW_COUNT"
  absolute_path_string = "DATABASE.SCHEMA.TABLE"
  connection_id        = "your-connection-uuid"
  entity_type          = "TABLE"
  cron_tab             = "0 */4 * * *"
  description          = "Monitors row count changes"
  is_enabled           = true

  # Basic config
  config_time_zone           = "America/New_York"
  config_custom_where_clause = "status = 'active'"
  config_group_by_columns    = ["region", "product_type"]

  # Incremental clause (check only recent data)
  config_incremental_clause_column_name      = "created_at"
  config_incremental_clause_duration_days    = 7
  config_incremental_clause_duration_hours   = 0
  config_incremental_clause_duration_minutes = 0

  # Alert rule configuration
  config_alert_rule_type                      = "ANOMALY"
  config_alert_rule_sensitivity               = 3.0
  config_alert_rule_num_failures_before_alert = 2
}
