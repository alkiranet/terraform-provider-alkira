resource "alkira_lumen_intelligent_gateway" "example" {
  name                   = "example-gateway"
  tier                   = "10GBPS"
  description            = "Lumen Intelligent Gateway managed by Terraform"
  billing_account_number = "1-1ABCDE-F"
}
