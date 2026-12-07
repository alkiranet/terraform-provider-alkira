resource "alkira_connector_lumen_intelligent_gateway" "example" {
  name                         = "example-lumen-connector"
  size                         = "SMALL"
  description                  = "example connector"
  cxp                          = "US-WEST"
  group                        = alkira_group.group1.name
  lumen_intelligent_gateway_id = alkira_lumen_intelligent_gateway.example.id
  loopback_prefix              = "10.30.0.0/26"

  segment_options {
    segment_id               = alkira_segment.segment1.id
    advertise_on_prem_routes = true
    disable_internet_exit    = false
  }

  instance {
    name           = "instance1"
    on_ramp_region = "us-east-1 - US East (N. Virginia) - Reston"
  }

  instance {
    name           = "instance2"
    on_ramp_region = "us-east-1 - US East (N. Virginia) - Ashburn 100G"
  }
}
