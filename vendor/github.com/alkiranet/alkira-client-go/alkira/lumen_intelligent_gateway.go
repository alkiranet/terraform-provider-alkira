// Copyright (C) 2026 Alkira Inc. All Rights Reserved.

package alkira

import (
	"encoding/json"
	"fmt"
)

type LumenIntelligentGateway struct {
	Name                 string      `json:"name"`
	Tier                 string      `json:"tier"`
	Description          string      `json:"description"`
	BillingAccountNumber string      `json:"billingAccountNumber,omitempty"`
	Id                   json.Number `json:"id,omitempty"`           // RESPONSE ONLY
	NativeId             string      `json:"nativeId,omitempty"`     // RESPONSE ONLY
	State                string      `json:"state,omitempty"`        // RESPONSE ONLY
	External             bool        `json:"external,omitempty"`     // RESPONSE ONLY
	ConnectorIds         []int       `json:"connectorIds,omitempty"` // RESPONSE ONLY
}

// NewLumenIntelligentGateway new Lumen Intelligent Gateway, as peering_gateway_aws_tgw.go does
func NewLumenIntelligentGateway(ac *AlkiraClient) *AlkiraAPI[LumenIntelligentGateway] {
	uri := fmt.Sprintf("%s/tenantnetworks/%s/lumen-intelligent-gateways", ac.URI, ac.TenantNetworkId)
	api := &AlkiraAPI[LumenIntelligentGateway]{ac, uri, false}
	return api
}

// lumenIntelligentGatewayListResponse is the gateway list page shape: always
// paginated, with no name filter and no ?paginated=false switch, unlike the
// generic AlkiraAPI.GetByName's bare array.
type lumenIntelligentGatewayListResponse struct {
	Data       []LumenIntelligentGateway `json:"data"`
	Pagination Pagination                `json:"pagination"`
}

const lumenIntelligentGatewayPageLimit = 100

// GetLumenIntelligentGatewayByName walks the offset/limit pages of the gateway list
// and matches name exactly. It does not use the generic AlkiraAPI.GetByName,
// which expects a bare array and a ?paginated=false switch this list doesn't
// support.
func GetLumenIntelligentGatewayByName(ac *AlkiraClient, name string) (*LumenIntelligentGateway, string, error) {
	if len(name) == 0 {
		return nil, "", fmt.Errorf("GetLumenIntelligentGatewayByName: invalid resource name")
	}

	baseUri := fmt.Sprintf("%s/tenantnetworks/%s/lumen-intelligent-gateways", ac.URI, ac.TenantNetworkId)

	var matches []LumenIntelligentGateway
	var state string
	offset := 0

	for {
		uri := fmt.Sprintf("%s?offset=%d&limit=%d", baseUri, offset, lumenIntelligentGatewayPageLimit)

		data, pageState, err := ac.get(uri)
		if err != nil {
			return nil, pageState, fmt.Errorf("GetLumenIntelligentGatewayByName: failed to get page at offset %d: %w", offset, err)
		}
		state = pageState

		var page lumenIntelligentGatewayListResponse
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, state, fmt.Errorf("GetLumenIntelligentGatewayByName: failed to unmarshal page at offset %d: %w", offset, err)
		}

		for _, gw := range page.Data {
			if gw.Name == name {
				matches = append(matches, gw)
			}
		}

		offset += len(page.Data)

		if len(page.Data) == 0 || offset >= page.Pagination.Hits {
			break
		}
	}

	if len(matches) != 1 {
		return nil, state, fmt.Errorf("GetLumenIntelligentGatewayByName: found %d Lumen Intelligent Gateways named %q, want exactly 1", len(matches), name)
	}

	return &matches[0], state, nil
}
