resource "alkira_gcp_dedicated_interconnect" "example" {
  name              = "example-dc-1"
  description       = "Primary circuit for the example data centre"
  location          = "sjc-zone1-6"
  link_type         = "ETHERNET_10G_LR"
  customer_name     = "Example Corp"
  noc_contact_email = "noc@example.com"
}
