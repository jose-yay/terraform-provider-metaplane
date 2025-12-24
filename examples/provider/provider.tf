terraform {
  required_providers {
    metaplane = {
      source = "jose-yay/metaplane"
    }
  }
}

provider "metaplane" {
  # API token is required - set via METAPLANE_API_TOKEN environment variable
  # or specify directly (not recommended for security reasons):
  # api_token = "your-api-token-here"

  # Optional: Override API endpoint (defaults to https://dev.api.metaplane.dev/v1)
  # api_endpoint = "https://dev.api.metaplane.dev/v1"
}
