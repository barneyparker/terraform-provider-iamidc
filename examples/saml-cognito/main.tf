terraform {
  required_providers {
    iamidc = {
      source  = "bparkeyparker/iamidc"
      version = "0.1.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "iamidc" {
  region = "us-east-1"
}

provider "aws" {
  region = "us-east-1"
}

# Create Cognito User Pool
resource "aws_cognito_user_pool" "example" {
  name = "example-user-pool"
}

# Create Cognito User Pool Domain
resource "aws_cognito_user_pool_domain" "example" {
  domain       = "example-app-domain"
  user_pool_id = aws_cognito_user_pool.example.id
}

# Create SAML Application in IAM Identity Center
resource "iamidc_saml_application" "example" {
  display_name = "Cognito SAML App"
  description  = "SAML application integrated with Cognito"
}

# Configure Service Provider with Cognito details
resource "iamidc_saml_application_sp_config" "example" {
  instance_id    = iamidc_saml_application.example.id
  acs_url        = "https://${aws_cognito_user_pool_domain.example.domain}.auth.us-east-1.amazoncognito.com/saml2/acs"
  audience       = "urn:amazon:cognito:sp:${aws_cognito_user_pool.example.id}"
  name_id_format = "email"
  session_ttl    = "PT1H"
}

# Outputs
output "idc_metadata_url" {
  description = "Use this URL in your IdP configuration"
  value       = iamidc_saml_application.example.metadata_url
}

output "idc_issuer_url" {
  description = "Use this as the issuer in OIDC IdP configuration"
  value       = iamidc_saml_application.example.issuer_url
}

output "cognito_acs_url" {
  description = "Cognito ACS URL for SAML configuration"
  value       = "https://${aws_cognito_user_pool_domain.example.domain}.auth.us-east-1.amazoncognito.com/saml2/acs"
}

output "cognito_user_pool_id" {
  value = aws_cognito_user_pool.example.id
}
