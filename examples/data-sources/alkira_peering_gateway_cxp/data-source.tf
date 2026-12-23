# Lookup by name
data "alkira_peering_gateway_cxp" "by_name" {
  name = "my-peering-gateway"
}

# Lookup by ID
data "alkira_peering_gateway_cxp" "by_id" {
  id = 12345
}
