---
subcategory: "Release Notes"
page_title: "v1.71.1"
description: |-
    Release notes for v1.71.1
---

# Alkira Terraform Provider v1.71.1 Release Notes

## Overview

Version 1.71.1 is a patch release on v1.71.0. It fixes FortiFlex (`POINT_BASED`) licensing for Fortinet firewall services.

---

## Bug Fixes

- **Fortinet Firewall (`alkira_service_fortinet`):** A `BRING_YOUR_OWN` service with `license_scheme = "POINT_BASED"` now gets a FortiFlex license. Previously, each instance was created with a term-based license and no flex token, so the FortiGate came up unlicensed. Each instance now takes its FortiFlex token from the new sensitive argument `instances.flex_token`. Also fixed an instance with no license key that used the license key of the previous instance.

---

## Upgrade Instructions

### From v1.71.0 to v1.71.1

1. **Fortinet Services With `license_scheme = "POINT_BASED"`:**
   - Set `flex_token` on each instance. A `POINT_BASED` instance without `flex_token` now fails before it is created.
   - The token is sent only when an instance is created. Adding or changing `flex_token` on an existing instance does not change its license.
   - To license an existing instance, recreate it, for example with `terraform apply -replace`, or contact Alkira support.

2. **Fortinet Services With `license_scheme = "TERM_BASED"`:**
   - Don't set `flex_token`. A `TERM_BASED` instance with `flex_token` now fails before it is created.

3. **Compatibility.** Apart from the items above, existing configurations plan and apply unchanged. No state migration is required.
