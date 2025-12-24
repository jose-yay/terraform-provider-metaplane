# Fetch a specific monitor by its UUID
data "metaplane_monitor" "example" {
  id = "01234567-89ab-cdef-0123-456789abcdef"
}

# Use the monitor data in outputs or other resources
output "monitor_name" {
  value = data.metaplane_monitor.example.name
}

output "monitor_type" {
  value = data.metaplane_monitor.example.type
}

output "is_enabled" {
  value = data.metaplane_monitor.example.is_enabled
}
