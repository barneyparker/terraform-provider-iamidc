terraform {
  required_providers {
    iamidc = {
      source  = "bparkeyparker/iamidc"
      version = "0.1.0"
    }
  }
}

provider "iamidc" {
  region = "us-east-1"
}

resource "iamidc_saml_application" "example" {
  display_name = "my-saml-app"
  description  = "Example SAML application"
}

resource "iamidc_saml_application_sp_config" "example" {
  instance_id = iamidc_saml_application.example.id
  acs_url     = "https://example.com/saml/acs"
  audience    = "https://example.com"
}

output "metadata_url" {
  value = iamidc_saml_application.example.metadata_url
}

output "issuer_url" {
  value = iamidc_saml_application.example.issuer_url
}
