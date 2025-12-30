# Look up a connection by name
data "metaplane_connection" "snowflake" {
  name = "snowflake"
}

# Output the connection details
output "connection_id" {
  value = data.metaplane_connection.snowflake.id
}

output "connection_type" {
  value = data.metaplane_connection.snowflake.type
}

output "connection_status" {
  value = data.metaplane_connection.snowflake.status
}
