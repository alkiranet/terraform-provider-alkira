data "alkira_multi_cloud_gateway" "test" {
  name = "test"
}

output "native_id" {
  value = data.alkira_multi_cloud_gateway.test.native_id
}
