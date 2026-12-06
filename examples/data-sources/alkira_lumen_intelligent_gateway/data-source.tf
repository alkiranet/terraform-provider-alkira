data "alkira_lumen_intelligent_gateway" "test" {
  name = "test"
}

output "native_id" {
  value = data.alkira_lumen_intelligent_gateway.test.native_id
}
