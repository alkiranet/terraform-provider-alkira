# Unreleased

User-visible changes since the last release. Renamed to the release version when cut (e.g. `v1.6.0.md`).

## Infoblox service — an imported service plans cleanly (AK-78888)

After `terraform import`, `alkira_service_infoblox` no longer plans an in-place change on every run for `shared_secret`, `grid_master.username`, `grid_master.password` and `instance.password` (and `instance.join_token`). The API returns only credential IDs, so these values are empty in state after an import. Their diff is now suppressed when the credential ID is in state, and an update after an import keeps the existing credentials. The new computed attribute `shared_secret_credential_id` holds the shared secret's credential ID.

**Impact:** imported services plan `0 to change`. On an imported service, a change to one of these secrets is not planned (see the resource's Import section). An update with an unchanged `shared_secret` now reuses its credential instead of creating a new one each time. The next refresh fills `shared_secret_credential_id`; no state migration is required.

## Policy rule — `application_ids` is deprecated (AK-77754)

`application_ids` on `alkira_policy_rule` is deprecated. Applications are no longer supported on the Alkira platform, and the attribute will be removed in a future release.

**Impact:** configurations that set `application_ids` now get a deprecation warning on every plan. Once the corresponding platform change rolls out, a request that sets a value will be rejected, so remove the attribute from your configuration. Configurations that omit it are unaffected. No state migration is required.

## Firewall services — `segment_options.groups` is now a set, stopping a perpetual diff (AK-77702)

`groups` inside `segment_options` on `alkira_service_pan`, `alkira_service_fortinet`, `alkira_service_checkpoint` and `alkira_service_cisco_ftdv` is now `Set of String` instead of `List of String`. The API stores a zone's groups as a set and returns them in no fixed order. As an ordered list, a different order re-hashed the whole `segment_options` block, so every plan after create removed and re-added it with the same groups and sent an update for the service.

**Impact:** these services now plan clean when only the order of `groups` differs, and the order in configuration no longer matters. Adding or removing a group still plans a change. Existing state loads as-is; no state migration is required. A group listed twice in one block is now collapsed to one, as the API already did. Expressions that index `groups` by position need `tolist()`.

## NAT policy — `allow_overlapping_outbound_destination_prefixes` (AK-75707)

`alkira_policy_nat` has a new optional bool, `allow_overlapping_outbound_destination_prefixes` (default `false`, **BETA**). When it is `true`, the policy's `OUTBOUND` DNAT rules may share a pre-translated destination prefix with `OUTBOUND` DNAT rules of other policies in the segment, provided their destination track prefixes are equal. The policy must contain at least one `OUTBOUND` rule with destination translation, and the tenant must be enabled for outbound DNAT; otherwise Alkira rejects the request.

**Impact:** existing policies plan with no changes. The provider now always sends the value, so the next update of a policy stores `false` where it previously stored nothing (same behaviour). A policy where the option was enabled outside Terraform now shows `true -> false` in the plan until the configuration sets it.

## Advanced IPSec connector — imported tunnels using an overlay reservation now plan cleanly (AK-76265)

For an `alkira_connector_ipsec_adv` tunnel that uses `customer_end_overlay_ip_reservation_id`, the provider no longer writes the backend-derived `customer_end_overlay_ip` into state. Previously both values landed in state, so `terraform plan -generate-config-out` emitted both lines and the generated config failed with "tunnel customer_end_overlay_ip and customer_end_overlay_ip_reservation_id are mutually exclusive".

**Impact:** importing such a connector now plans `1 to import, 0 to change` with no hand edits. For existing reservation-based tunnels, the next refresh clears `customer_end_overlay_ip` in state; this is not a plan diff and makes no API change. Tunnels that set `customer_end_overlay_ip` directly are unchanged. Anything that reads `customer_end_overlay_ip` as an attribute of a reservation-based tunnel now gets an empty string.

## Routing policy — no drift on OUTBOUND-only fields for INBOUND policies (AK-75598)

`advertise_internet_exit` and `enable_as_override` on `alkira_policy_routing` no longer show a diff when `direction` is `INBOUND`. The API doesn't return them for INBOUND policies, and the provider doesn't send them.

**Impact:** imported INBOUND policies no longer plan `1 to change` on every run. Values set for these fields on an INBOUND policy are ignored, as before. No state migration is required.

## F5 load balancer — `f5_mgmt_public_ip` now populated on read (AK-76512)

`alkira_service_f5_lb` now fills `instance[*].instance_metadata[*].f5_mgmt_public_ip` from the instance-level management IP that the API returns. It was previously empty after create, import and refresh.

**Impact:** the next refresh writes the management IP into state. Read-only attribute: no config changes and no write calls to the API.

## IPSec connectors — `routing_options` changes are now visible in plan (AK-75926)

`routing_options` on `alkira_connector_ipsec` and `alkira_connector_ipsec_adv` is now a `List` (max 1) instead of a `Set`. As a set, the sensitive `bgp_auth_key` hid the whole block, so a plan that removed `local_asn` (which drops the customer's BGP session) showed only a masked replace. Now only `bgp_auth_key` is masked and changes such as `local_asn "27205" -> null` are shown. A state migration (`SchemaVersion` 0 → 1) runs automatically.

The same change exposed older bugs in these blocks, which are also fixed:

- `bgp_auth_key` was ignored for `type = "BOTH"`: it was never sent to Alkira, so those connectors ran BGP without MD5 auth and showed a diff on every plan.
- `alkira_connector_ipsec_adv` now reports a missing `availability` as `IPSEC_INTERFACE_PING`, as `alkira_connector_ipsec` already did, instead of showing a diff on every plan.
- `alkira_connector_ipsec_adv` no longer crashes on refresh when the API returns no static or dynamic routing.
- `alkira_connector_ipsec` now shows drift when routing options are removed outside Terraform, instead of keeping the old values in state.

**Impact:**
- The first plan after upgrading still masks `routing_options` and shows a one-time update ("this block will no longer be marked as sensitive"). Applying it makes no API change. Apply it before making routing changes; `terraform apply -refresh-only` does not clear it.
- Two identical `routing_options` blocks, previously merged by the set, now fail with "Too many routing_options blocks". Remove the duplicate.
- **Connectors with `type = "BOTH"` and `bgp_auth_key` set:** the next apply sends the key to Alkira for the first time and enables MD5 auth on the BGP session. If the peer is not configured with the same key, the session goes down. Confirm the peer's key before applying, or remove `bgp_auth_key` from the configuration to keep the current behaviour.

## Azure VNET connector — `peering_gateway_cxp_id = 0` is treated as unset, and import no longer writes it (AK-76131)

A configured `peering_gateway_cxp_id = 0` on `alkira_connector_azure_vnet` now plans the same as an omitted value: the gateway ID in state is kept and sent on update. Read leaves the attribute null when the API returns no gateway, so `terraform plan -generate-config-out` no longer writes `peering_gateway_cxp_id = 0` for a connector without one.

**Impact:** configurations that contain `peering_gateway_cxp_id = 0`, such as those generated by import before a gateway was assigned, no longer plan `<id> -> 0` once the backend assigns a gateway, and updates to a provisioned connector no longer fail with `400 The CXP Peering Gateway of connector '<name>' cannot be updated after it is provisioned.` A configured `0` no longer clears the gateway on an unprovisioned connector; set an explicit ID to change it. If the API stops returning a gateway, state keeps the last known ID instead of `0`. No state migration is required.

## Segment IDs are validated before the segment lookup, across every resource that takes one (AK-74389)

`getSegmentNameById` turns a `segment_id` from configuration into `GET /segments/<value>` and passed the value through unchecked, so a segment **name** reached the backend, which answers a non-numeric id with a 500. The client retries a 500 five times with escalating backoff, so an apply spent around four minutes on six requests before failing on `giving up after 6 attempt(s): retryable status code: 500`. The value is now checked against the segment ID pattern first, and a name fails in about a second with an error naming the value and pointing at `alkira_segment.example.id`. Leading zeros are rejected for the same reason they are on `alkira_segment_resource`: the backend accepts `GET /segments/0690` and answers with id `690`, which Read then writes back to state against the config that produced it.

This covers the 36 call sites that reach `getSegmentNameById` directly, the six services that reach it through `convertSegmentIdsToSegmentNames`, and `segment_options.segment_id`, which ran the same lookup inline.

The check also bounds the value to a 64-bit integer. The backend parses the path segment as a Java `Long`, so an id with too many digits drew the same 500 and the same retries as a name. `alkira_list_dns_server.segment_id` now validates at plan time, and it, `alkira_segment_resource.segment_id` and `alkira_segment_resource_share.designated_segment_id` apply the same rules at plan time that the lookup applies at apply, the 64-bit bound included. An invalid value in one of those three fields blocks `terraform plan`, `terraform apply` and `terraform destroy` for the root module until it changes. The remaining `segment_id` fields keep apply-time validation only.

Three code paths discarded the lookup error and sent an empty segment name to the API: `global_protect_segment_options` at the top level of `alkira_service_pan` and inside its `instance` blocks, and the `firepower_management_center` block of `alkira_service_cisco_ftdv`. A fourth, `alkira_connector_remote_access`, dropped every segment name and continued with none. All four now report the failure. `alkira_service_pan`, `alkira_service_cisco_ftdv`, `alkira_service_checkpoint`, `alkira_service_fortinet`, `alkira_service_bluecat`, `alkira_service_f5_lb` and `alkira_service_infoblox` now resolve every segment before creating or updating any credential. A rejected `segment_id` no longer leaves an orphaned credential in the tenant on each retried apply, and an update no longer changes a stored credential before failing. Services that create a service-level credential still create it before their management, instance and license credentials, so a service credential the backend rejects leaves none of those behind.

**Impact:** configurations that pass a bare numeric segment id, including `alkira_segment.example.id`, are unaffected. Outside the four paths above, a configuration that passes a segment name already failed; it now fails in a second with a message that says what to change, instead of after four minutes with a backend status code. `alkira_service_pan` documented the top-level `global_protect_segment_options.segment_id` as a segment name, and with `global_protect_enabled = true` a name there applied with an empty segment and showed a diff on every plan. That configuration now fails at apply, including on the next unrelated update of the service: replace the value with `alkira_segment.<name>.id`. A zero-padded, whitespace-padded, sign-prefixed or hexadecimal id (`0690`, `" 1145"`, `+7`, `0x10`) previously resolved, because the backend's `Long` conversion accepts those forms, and now fails: change it to the bare numeric id. For the four paths above, a failure that previously produced a silently wrong API request now stops the apply. No state migration is required.

## IPSec, Advanced IPSec, AWS Direct Connect, ExpressRoute and GCP Interconnect connectors — new `local_asn` (AK-74214)

A new optional `local_asn` sets the ASN that Alkira presents to the connector's BGP peer in place of the segment's own ASN. It is in `routing_options` on `alkira_connector_ipsec` and `alkira_connector_ipsec_adv`, in `instance.segment_options` on `alkira_connector_aws_dx`, in `segment_options` on `alkira_connector_azure_expressroute`, and in `instances` on `alkira_connector_gcp_interconnect`.

**Impact:** new optional argument. Configurations that omit it are unaffected: Read writes `local_asn` only when the API returns a value, so they keep planning clean. Setting, changing or removing it changes the ASN the BGP peer sees, so the peer must be configured to match before you apply. No state migration is required.

## Azure VNET connector — a multi-prefix subnet can be written as one `vnet_subnet` block (AK-74515)

`vnet_subnet` on `alkira_connector_azure_vnet` has a new `subnet_cidrs` (`Set of String`) for an Azure subnet with more than one address prefix. Before, the only way to write such a subnet was two `vnet_subnet` blocks with the same `subnet_id`, which the API rejects. `subnet_cidr` is now `Optional` and stays the form for single-prefix subnets. Exactly one of `subnet_cidr` and `subnet_cidrs` is required, and this is checked at plan time. `subnet_cidrs` must list every prefix of the subnet, and it requires the multi-prefix feature to be enabled on the tenant.

**Impact:** existing configurations that use `subnet_cidr` are unaffected and plan clean. A `vnet_subnet` block that sets neither field, or both, now fails at plan. No state migration is required.

## F5 load balancer — new writable `tunnel_protocol` (AK-74783)

`alkira_service_f5_lb` has a new top-level `tunnel_protocol`, `GRE` or `VXLAN`. On an AWS CXP it must be `VXLAN` to use an ILB, which Terraform could not configure before. When it is omitted the API picks the default for the cloud provider, `GRE` on AWS and `VXLAN` on Azure, and that value is read back into state. After the service is provisioned, `tunnel_protocol` can't change: a different value is rejected at plan. It is not `ForceNew`, so the load balancer is never replaced.

**Impact:** existing configurations can't set the field, so they are unaffected. The next refresh writes the API's value into state without a plan diff. No state migration is required.

## Policy rule list and UDR list — `rules` and `route` are now populated on refresh and import (AK-75539)

Read on `alkira_policy_rule_list` and `alkira_list_udr` passed API structs directly to state, which the SDK rejected. The error was discarded, so `rules` and `route` were never refreshed. After `terraform import` they stayed empty, and the first plan asked to add every rule and route again. Read now converts them correctly.

**Impact:** imports now plan clean. Drift on `rules` and `route` is now detected: a list changed outside Terraform shows a one-time in-place diff on the next plan that restores the configured entries. Configurations already in sync are unaffected. No HCL changes and no state migration are required.

## VMware SD-WAN connector — changing `activation_code` now updates the instance credential (AK-76634)

On `alkira_connector_vmware_sdwan`, a changed `activation_code` in a `virtual_edge` block was used only on first create. Later applies dropped it, so the credential kept the original code and provisioning failed with "Invalid activation key". The provider now compares each edge's `activation_code` with prior state and updates that credential in place, keeping its name. If the update request can't be built, the prior state is kept so the next apply tries again.

**Impact:** a changed `activation_code` now takes effect on apply. State written by `terraform import` holds no `activation_code`, so the first apply after an import updates every edge's credential with the configured code. No state migration is required.

## New resources and data sources — Lumen Intelligent Gateway

- `alkira_lumen_intelligent_gateway` (resource and data source) manages a Lumen Intelligent Gateway. Create waits until the gateway is `PROVISIONED`. Changing `tier` or `description` updates the gateway in place. Changing `name` or `billing_account_number` replaces it. The read-only `external` is `true` for a gateway created in Lumen Connect rather than from Alkira. Such a gateway can be imported but not deleted from Alkira, so `terraform destroy` fails for it.
- `alkira_connector_lumen_intelligent_gateway` (resource and data source) attaches a connector on an AWS CXP to a provisioned gateway. Its gateway attribute is `lumen_intelligent_gateway_id`. On update, `instance` blocks are matched to stored instances by `on_ramp_region` first, then by `name`. Each instance's `on_ramp_region` can change only before the instance is provisioned. `implicit_group_id` is read-only.

**Impact:** new types only. No effect on existing configurations or state.

## New resource and data source — Cisco Meraki SD-WAN connector (AK-75744, AK-77042, AK-77397, AK-77982)

`alkira_connector_meraki_sdwan` (resource and data source) manages a Meraki vMX connector on an Azure CXP. Each `instances` block is a vMX identified by `host_name`. `instances` is a list; reordering it plans a change, but the apply keeps every instance and its credential. Its `auth_token` is `Sensitive` and is stored as an Alkira credential. A new `auth_token` creates a new credential, so `credential_id` changes, and redeploys only that vMX. The API never returns the token, so the plan after `terraform import` shows no change for the instances when the configuration lists them in the imported order (`terraform state show`). The first apply that changes the connector records the configured `auth_token` without sending it and warns "AUTH TOKEN NOT SENT". The recorded token is not compared with the deployed one. Until then, an `auth_token` change on an imported instance is not planned: to replace the token, first apply another change such as `description`, then set the new `auth_token`. The same applies to an instance whose credential was changed outside Terraform: the refresh clears its token and the plan shows no change.

**Impact:** new type only. No effect on existing configurations or state.
