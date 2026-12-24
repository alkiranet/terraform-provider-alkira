# Unreleased

User-visible changes since the last release. Renamed to the release version when cut (e.g. `v1.6.0.md`).

## Infoblox service — anycast `ips`/`backup_cxps` changed to sets (AK-79048)

`ips` and `backup_cxps` inside `anycast` of `alkira_service_infoblox` are now `Set of String` instead of `List of String`. The API returns these values in a different order than configured. As ordered lists they re-hashed the anycast block, so every plan showed the block as removed and re-added. As sets, order no longer matters.

A state migration (`SchemaVersion` 0 → 1) re-keys existing state from positional to set form on first refresh.

**Impact:** Infoblox services that previously showed a perpetual no-op diff on `anycast` now plan clean. No HCL changes are required. The migration runs automatically. Set elements have no index, so an expression such as `one(alkira_service_infoblox.example.anycast).ips[0]` must become `tolist(one(alkira_service_infoblox.example.anycast).ips)[0]`.

## Fortinet firewall — `flex_token` for POINT_BASED licenses (AK-79319)

`alkira_service_fortinet` has a new sensitive instance argument, `flex_token`. The provider now creates each instance credential with the service's `license_scheme` and, for `POINT_BASED`, the flex token. Before this change, every instance credential was stored as `TERM_BASED` with no flex token, so a `POINT_BASED` FortiGate came up without a FortiFlex license.

**Impact:** `BRING_YOUR_OWN` services with `license_scheme = "POINT_BASED"` now need `flex_token` on each instance. A `POINT_BASED` instance without it, or a `TERM_BASED` instance with it, fails before any credential is created. The token is sent only when the instance credential is created: on an existing instance, adding or changing `flex_token` does not update the credential. Recreate the instance for the change to take effect. `PAY_AS_YOU_GO` services are unchanged. No state migration is required.

## Infoblox service — an imported service plans cleanly (AK-78888)

After `terraform import`, `alkira_service_infoblox` no longer plans an in-place change on every run for `shared_secret`, `grid_master.username`, `grid_master.password` and `instance.password` (and `instance.join_token`). The API returns only credential IDs, so these values are empty in state after an import. Their diff is now suppressed when the credential ID is in state, and an update after an import keeps the existing credentials. The new computed attribute `shared_secret_credential_id` holds the shared secret's credential ID.

**Impact:** imported services plan `0 to change`. On an imported service, a change to one of these secrets is not planned (see the resource's Import section). An update with an unchanged `shared_secret` now reuses its credential instead of creating a new one each time. The next refresh fills `shared_secret_credential_id`; no state migration is required.

## Policy rule — `application_ids` is deprecated (AK-77754)

`application_ids` on `alkira_policy_rule` is deprecated. Applications are no longer supported on the Alkira platform, and the attribute will be removed in a future release.

**Impact:** configurations that set `application_ids` now get a deprecation warning on every plan. Once the corresponding platform change rolls out, a request that sets a value will be rejected, so remove the attribute from your configuration. Configurations that omit it are unaffected. No state migration is required.

## NAT policy — `allow_overlapping_outbound_destination_prefixes` (AK-75707)

`alkira_policy_nat` has a new optional bool, `allow_overlapping_outbound_destination_prefixes` (default `false`, **BETA**). When it is `true`, the policy's `OUTBOUND` DNAT rules may share a pre-translated destination prefix with `OUTBOUND` DNAT rules of other policies in the segment, provided their destination track prefixes are equal. The policy must contain at least one `OUTBOUND` rule with destination translation, and the tenant must be enabled for outbound DNAT; otherwise Alkira rejects the request.

**Impact:** existing policies plan with no changes. The provider now always sends the value, so the next update of a policy stores `false` where it previously stored nothing (same behaviour). A policy where the option was enabled outside Terraform now shows `true -> false` in the plan until the configuration sets it.

## New resources and data sources — Lumen Intelligent Gateway

- `alkira_lumen_intelligent_gateway` (resource and data source) manages a Lumen Intelligent Gateway. Create waits until the gateway is `PROVISIONED`. Changing `tier` or `description` updates the gateway in place. Changing `name` or `billing_account_number` replaces it. The read-only `external` is `true` for a gateway created in Lumen Connect rather than from Alkira. Such a gateway can be imported but not deleted from Alkira, so `terraform destroy` fails for it.
- `alkira_connector_lumen_intelligent_gateway` (resource and data source) attaches a connector on an AWS CXP to a provisioned gateway. Its gateway attribute is `lumen_intelligent_gateway_id`. On update, `instance` blocks are matched to stored instances by `on_ramp_region` first, then by `name`. Each instance's `on_ramp_region` can change only before the instance is provisioned. `implicit_group_id` is read-only.

**Impact:** new types only. No effect on existing configurations or state.

## New resource and data source — Cisco Meraki SD-WAN connector (AK-75744, AK-77042, AK-77397, AK-77982)

`alkira_connector_meraki_sdwan` (resource and data source) manages a Meraki vMX connector on an Azure CXP. Each `instances` block is a vMX identified by `host_name`. `instances` is a list; reordering it plans a change, but the apply keeps every instance and its credential. Its `auth_token` is `Sensitive` and is stored as an Alkira credential. A new `auth_token` creates a new credential, so `credential_id` changes, and redeploys only that vMX. The API never returns the token, so the plan after `terraform import` shows no change for the instances when the configuration lists them in the imported order (`terraform state show`). The first apply that changes the connector records the configured `auth_token` without sending it and warns "AUTH TOKEN NOT SENT". The recorded token is not compared with the deployed one. Until then, an `auth_token` change on an imported instance is not planned: to replace the token, first apply another change such as `description`, then set the new `auth_token`. The same applies to an instance whose credential was changed outside Terraform: the refresh clears its token and the plan shows no change.

**Impact:** new type only. No effect on existing configurations or state.
