---
subcategory: "Release Notes"
page_title: "v1.71.1"
description: |-
    Release notes for v1.71.1
---

# Alkira Terraform Provider v1.71.1 Release Notes

## Overview

Version 1.71.1 is a patch release that fixes licensing for FortiFlex (point-based) Fortinet firewall instances.

---

## Bug Fixes

- **Fortinet Firewall (`alkira_service_fortinet`):** Added `flex_token` to `instances` for FortiFlex licenses. Previously, every instance was licensed as term-based, so a `BRING_YOUR_OWN` service with `license_scheme = "POINT_BASED"` came up without a license.
- **Fortinet Firewall (`alkira_service_fortinet`):** An instance with no license key no longer reuses the key of the previous instance.

---

## Upgrade Instructions

### From v1.71.0 to v1.71.1

1. **FortiFlex (`POINT_BASED`) Services:**
   - Set `flex_token` on each instance. Creating a new instance without it now fails.
   - Setting `flex_token` on a `TERM_BASED` service is an error.

2. **Existing Instances:**
   - The license is applied only when an instance is created. Adding or changing `flex_token` on an existing instance doesn't update its license.
   - To fix an instance created without a FortiFlex license, replace it (`terraform apply -replace`), or contact Alkira support.

3. **Compatibility.** `PAY_AS_YOU_GO` and `TERM_BASED` services are unchanged. No state migration is required.
