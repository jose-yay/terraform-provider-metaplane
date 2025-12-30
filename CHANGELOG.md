## 0.2.0 (December 29, 2025)

FEATURES:

**Data Sources**:
- `metaplane_connection` - Look up connection by name to retrieve connection ID dynamically

IMPROVEMENTS:
- Added GetConnections client method to list all connections
- Users can now reference connections by name instead of hardcoding UUIDs
- Auto-generated documentation for new data source

## 0.1.0 (December 23, 2025)

### Initial Development

This provider was built following the HashiCorp Terraform Plugin Framework tutorial series.

FEATURES:

**Resources**:
- `metaplane_monitor` - Create and manage Metaplane data quality monitors
  - Full CRUD operations (Create, Read, Update, Delete via disable)
  - Support for all monitor types (ROW_COUNT, FRESHNESS, COLUMN_COUNT, etc.)
  - Complete alert rule configuration with anomaly detection
  - Incremental clause support for time-windowed monitoring
  - Import existing monitors by ID

**Data Sources**:
- `metaplane_monitor` - Fetch monitor details by ID

**Testing**:
- Comprehensive acceptance test suite
- Tests for resource CRUD operations and import
- Data source read tests

**Documentation**:
- Auto-generated provider, resource, and data source documentation
- Sanitized examples with no sensitive data
- Clear limitations and workarounds documented

IMPROVEMENTS:
- Made `config_alert_rule_type` and `config_alert_rule_sensitivity` Optional+Computed to handle API defaults
- Added plan modifiers for immutable fields (type, connection_id, entity_type, absolute_path_string)
- Enforced UPPERCASE requirement for absolute_path_string with clear documentation
- Complete state synchronization after all operations

BREAKING CHANGES:
- Delete operation disables monitors instead of deleting them (API limitation)

NOTES:
- Only supports Snowflake-Metaplane connections currently
- Changing immutable fields (type, path, connection_id, entity_type) will trigger replacement which will fail
- absolute_path_string must be UPPERCASE to avoid drift
