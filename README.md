# Terraform Provider for Metaplane

Manage [Metaplane](https://www.metaplane.dev) data quality monitors using Terraform Infrastructure as Code.

This provider allows you to create, update, and manage Metaplane monitors programmatically, enabling version-controlled, reproducible data quality monitoring configurations.

## Features

- ✅ Create and manage Metaplane monitors with full configuration
- ✅ Support for all monitor types (ROW_COUNT, FRESHNESS, COLUMN_COUNT, CARDINALITY, etc.)
- ✅ Configure alert rules with anomaly detection
- ✅ Set monitoring schedules with cron expressions
- ✅ Import existing monitors into Terraform state
- ✅ Full CRUD operations (Create, Read, Update, Delete*)

*Note: Delete operation disables monitors as the Metaplane API doesn't support hard deletion. See [Limitations](#limitations) for details.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.24 (for development only)
- Metaplane account with API access

## Installation

Add this provider to your Terraform configuration:

```hcl
terraform {
  required_providers {
    metaplane = {
      source = "registry.terraform.io/jose-yay/metaplane"
      version = "~> 0.2"
    }
  }
}

provider "metaplane" {
  # API token set via METAPLANE_API_TOKEN environment variable
}
```

## Authentication

### Using Environment Variables (Recommended)

Set your Metaplane API token as an environment variable:

```bash
export METAPLANE_API_TOKEN="your-api-token-here"
```

### Inline Configuration (Not Recommended)

You can also specify the API token directly in your configuration (not recommended for security):

```hcl
provider "metaplane" {
  api_token = "your-api-token"
}
```

### Custom API Endpoint

To override the default API endpoint:

```hcl
provider "metaplane" {
  api_endpoint = "https://api.metaplane.dev/v1"  # Production endpoint
}
```

Default: `https://dev.api.metaplane.dev/v1`

## Quick Start

Create a simple freshness monitor for a Snowflake table:

```hcl
resource "metaplane_monitor" "my_table_freshness" {
  name                 = "users_table_freshness"
  type                 = "FRESHNESS"
  absolute_path_string = "MYDB.PUBLIC.USERS"
  connection_id        = "your-snow-connection-uuid"
  entity_type          = "TABLE"
  cron_tab             = "0 */6 * * *"  # Every 6 hours
}
```

See [examples/](examples/) for more comprehensive examples.

## Resources

### metaplane_monitor

Manages a Metaplane data quality monitor.

**Full documentation**: [docs/resources/monitor.md](docs/resources/monitor.md)

**Supported monitor types**:
- `ROW_COUNT` - Track table row count changes
- `FRESHNESS` - Monitor data freshness/staleness
- `COLUMN_COUNT` - Track column count changes
- `CARDINALITY` - Monitor unique value counts
- `UNIQUENESS`, `NULLNESS`, `PERCENT_ZERO`, `PERCENT_NEGATIVE`
- `MIN`, `MAX`, `MEAN`, `STDDEV` - Statistical metrics
- `CUSTOM` - Custom SQL-based monitors

**Key features**:
- Alert rule configuration with ML-based anomaly detection
- Incremental clause for checking recent data only
- Custom SQL and WHERE clauses
- Group by columns for segmented monitoring
- Configurable sensitivity and failure thresholds

## Data Sources

### metaplane_monitor

Fetches an existing monitor by ID.

**Full documentation**: [docs/data-sources/monitor.md](docs/data-sources/monitor.md)

**Example**:
```hcl
data "metaplane_monitor" "existing" {
  id = "01234567-89ab-cdef-0123-456789abcdef"
}
```

### metaplane_connection

Looks up a connection by name to retrieve its ID dynamically.

**Full documentation**: [docs/data-sources/connection.md](docs/data-sources/connection.md)

**Example**:
```hcl
data "metaplane_connection" "snowflake" {
  name = "snowflake"
}

resource "metaplane_monitor" "example" {
  connection_id = data.metaplane_connection.snowflake.id
  # ... other configuration
}
```

## Limitations

### 1. Snowflake Connections Only

⚠️ **This provider currently only supports Snowflake-Metaplane connections.**

- Monitors can only be created for Snowflake data warehouses
- Other connection types (DBT, Fivetran, etc.) are NOT supported
- Attempting to use non-Snowflake connection IDs may result in errors or unexpected behavior

### 2. Delete Behavior - Monitors Are Disabled, Not Deleted

⚠️ **CRITICAL: The Metaplane API does not support deleting monitors.**

**What happens when you run `terraform destroy`**:

1. Provider calls UPDATE API with `is_enabled = false`
2. Monitor stops running but remains in Metaplane
3. Monitor is removed from Terraform state

**Common Issue**: Recreating after destroy fails with "Monitor already exists"

```bash
# This will fail if you previously destroyed a same-type monitor on this table
terraform apply
# Error: "Monitor already exists for type FRESHNESS with id xxx"
```

**Solution - Import Instead of Create**:
```bash
# Step 1: Extract monitor ID from error message
# Error: "Monitor already exists for type FRESHNESS with id 019b1234-5678-90ab-cdef-1234567890ab"

# Step 2: Import the existing disabled monitor
terraform import metaplane_monitor.example 019b1234-5678-90ab-cdef-1234567890ab

# Step 3: Verify import successful
terraform state show metaplane_monitor.example

# Step 4: Apply to re-enable or update configuration
terraform apply
```

**Best Practice**: Treat monitor creation as permanent. Use `is_enabled = false` in your config instead of destroying if you want to temporarily disable.

### 3. Immutable Fields - Do NOT Trigger Replacement

⚠️ **CRITICAL: Avoid changing fields that force resource replacement**

**These fields cannot be changed after creation**:
- `type` - Monitor type (FRESHNESS, ROW_COUNT, etc.)
- `absolute_path_string` - Database path (DATABASE.SCHEMA.TABLE)
- `connection_id` - Connection UUID
- `entity_type` - Entity type (TABLE, COLUMN, DATABASE, SCHEMA)

**Why this is critical**:
1. Changing these fields triggers Terraform **replacement** (destroy then recreate)
2. Destroy **disables** the monitor (doesn't delete it)
3. Recreate **fails** with "Monitor already exists" error
4. You're stuck in a broken state

**How to handle if you need to change immutable fields**:
```bash
# Option 1: Manually delete in Metaplane UI first
# 1. Go to Metaplane UI and delete the monitor
# 2. Run: terraform apply  # Will recreate successfully

# Option 2: Import and modify instead
# 1. Don't change the immutable field
# 2. Create a NEW monitor resource with different name/path if needed
```

**Best Practice**: Design your monitors carefully before creation. Immutable fields are permanent.

### 4. Uppercase Paths Required

⚠️ **The `absolute_path_string` field MUST be UPPERCASE**

The Metaplane API normalizes all paths to uppercase. Using lowercase will cause Terraform to detect perpetual drift.

✅ **Correct**: `"MYDB.PUBLIC.USERS"`
❌ **Wrong**: `"mydb.public.users"`

Using lowercase will trigger resource replacement on every `terraform apply`.

### 5. API Defaults

The following fields have API-provided defaults and can be omitted:
- `config_alert_rule_type` - Defaults to `"ANOMALY"`
- `config_alert_rule_sensitivity` - Defaults to `3.0`

## Development

### Building the Provider

```bash
git clone https://github.com/YOUR_USERNAME/terraform-provider-metaplane
cd terraform-provider-metaplane
go install
```

### Running Acceptance Tests

Acceptance tests create real monitors in your Metaplane environment:

```bash
export METAPLANE_API_TOKEN="your-dev-api-token"
export TF_ACC=1

# Run all tests
go test -v ./internal/provider/

# Run specific test
go test -v ./internal/provider/ -run TestAccMonitorResource_Basic
```

**Note**: Tests use real API calls and will create/disable monitors. Use a dev/test environment.

### Generating Documentation

```bash
cd tools
go generate ./...
```

This generates documentation in `docs/` directory from schema descriptions and examples.

## Examples

See the [examples/](examples/) directory for:
- **Provider configuration** - [examples/provider/provider.tf](examples/provider/provider.tf)
- **Resource examples** - [examples/resources/metaplane_monitor/](examples/resources/metaplane_monitor/)
  - Minimal monitor configuration
  - Comprehensive monitor with all options
- **Data source usage**:
  - [metaplane_monitor](examples/data-sources/metaplane_monitor/) - Fetch monitor by ID
  - [metaplane_connection](examples/data-sources/metaplane_connection/) - Look up connection by name
- **Import commands** - [examples/resources/metaplane_monitor/import.sh](examples/resources/metaplane_monitor/import.sh)

## Documentation

Full documentation is available in the [docs/](docs/) directory:
- [Provider Configuration](docs/index.md) - Provider setup and authentication
- [metaplane_monitor Resource](docs/resources/monitor.md) - Complete resource documentation with all attributes
- [metaplane_monitor Data Source](docs/data-sources/monitor.md) - Fetch monitor by ID
- [metaplane_connection Data Source](docs/data-sources/connection.md) - Look up connection by name

## Contributing

See [CHANGELOG.md](CHANGELOG.md) for development history.

## License

Mozilla Public License 2.0 (MPL-2.0)

## Links

- [Metaplane Website](https://www.metaplane.dev)
- [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework)
- [Provider Documentation](docs/)

---

