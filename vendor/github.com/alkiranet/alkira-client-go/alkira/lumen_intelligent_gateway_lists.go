// Copyright (C) 2026 Alkira Inc. All Rights Reserved.

package alkira

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// BillingAccount is one of the tenant's Lumen billing account numbers
// (BANs).
type BillingAccount struct {
	CustomerNumber       string `json:"customerNumber"`
	BillingAccountNumber string `json:"billingAccountNumber"`
	BillingAccountName   string `json:"billingAccountName"`
}

// LumenIntelligentGatewayOnRampRegion is a Lumen on-ramp of a CXP's cloud provider
// region.
type LumenIntelligentGatewayOnRampRegion struct {
	Name           string `json:"name"`
	ProviderRegion string `json:"providerRegion"`
}

// billingAccountListResponse is one page of the billing-account list:
// always paginated, as lumenIntelligentGatewayListResponse is for the gateway list.
type billingAccountListResponse struct {
	Data       []BillingAccount `json:"data"`
	Pagination Pagination       `json:"pagination"`
}

// lumenIntelligentGatewayOnRampRegionListResponse is one page of the gateway
// on-ramp-region list.
type lumenIntelligentGatewayOnRampRegionListResponse struct {
	Data       []LumenIntelligentGatewayOnRampRegion `json:"data"`
	Pagination Pagination                            `json:"pagination"`
}

// GetBillingAccounts lists the tenant's Lumen billing account numbers
// (BANs), walking the offset/limit pages as GetLumenIntelligentGatewayByName does
// for the gateway list. The list isn't tenant-network-scoped: every network of
// the tenant sees the same rows.
func GetBillingAccounts(ac *AlkiraClient) ([]BillingAccount, error) {
	baseUri := fmt.Sprintf("%s/billing-accounts", ac.URI)

	var accounts []BillingAccount
	offset := 0

	for {
		uri := fmt.Sprintf("%s?offset=%d&limit=%d", baseUri, offset, lumenIntelligentGatewayPageLimit)

		data, _, err := ac.get(uri)
		if err != nil {
			return nil, fmt.Errorf("GetBillingAccounts: failed to get page at offset %d: %w", offset, err)
		}

		var page billingAccountListResponse
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("GetBillingAccounts: failed to unmarshal page at offset %d: %w", offset, err)
		}

		accounts = append(accounts, page.Data...)
		offset += len(page.Data)

		if len(page.Data) == 0 || offset >= page.Pagination.Hits {
			break
		}
	}

	return accounts, nil
}

// GetLumenIntelligentGatewayOnRampRegions lists the Lumen on-ramp regions of cxp's
// cloud provider region, walking the offset/limit pages as
// GetLumenIntelligentGatewayByName does for the gateway list.
func GetLumenIntelligentGatewayOnRampRegions(ac *AlkiraClient, cxp string) ([]LumenIntelligentGatewayOnRampRegion, error) {
	if len(cxp) == 0 {
		return nil, fmt.Errorf("GetLumenIntelligentGatewayOnRampRegions: invalid cxp")
	}

	baseUri := fmt.Sprintf("%s/tenantnetworks/%s/lumen-intelligent-gateway-on-ramp-regions", ac.URI, ac.TenantNetworkId)

	var regions []LumenIntelligentGatewayOnRampRegion
	offset := 0

	for {
		uri := fmt.Sprintf("%s?cxp=%s&offset=%d&limit=%d", baseUri, url.QueryEscape(cxp), offset, lumenIntelligentGatewayPageLimit)

		data, _, err := ac.get(uri)
		if err != nil {
			return nil, fmt.Errorf("GetLumenIntelligentGatewayOnRampRegions: failed to get page at offset %d: %w", offset, err)
		}

		var page lumenIntelligentGatewayOnRampRegionListResponse
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("GetLumenIntelligentGatewayOnRampRegions: failed to unmarshal page at offset %d: %w", offset, err)
		}

		regions = append(regions, page.Data...)
		offset += len(page.Data)

		if len(page.Data) == 0 || offset >= page.Pagination.Hits {
			break
		}
	}

	return regions, nil
}
