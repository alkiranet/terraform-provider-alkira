// Copyright (C) 2026 Alkira Inc. All Rights Reserved.

package alkira

import (
	"encoding/json"
	"fmt"
)

type ConnectorLumenIntelligentGateway struct {
	Name                      string                                          `json:"name"`
	Description               string                                          `json:"description,omitempty"`
	Cxp                       string                                          `json:"cxp"`
	Group                     string                                          `json:"group,omitempty"`
	Size                      string                                          `json:"size"`
	Enabled                   bool                                            `json:"enabled"`
	BillingTags               []int                                           `json:"billingTags,omitempty"`
	Id                        json.Number                                     `json:"id,omitempty"`              // RESPONSE ONLY
	ConfigStatus              string                                          `json:"configStatus,omitempty"`    // RESPONSE ONLY
	ImplicitGroupId           int                                             `json:"implicitGroupId,omitempty"` // RESPONSE ONLY
	LumenIntelligentGatewayId int                                             `json:"lumenIntelligentGatewayId"`
	LoopbackPrefix            string                                          `json:"loopbackPrefix"`
	SegmentOptions            []ConnectorLumenIntelligentGatewaySegmentOption `json:"segmentOptions"`
	Instances                 []ConnectorLumenIntelligentGatewayInstance      `json:"instances"`
}

type ConnectorLumenIntelligentGatewaySegmentOption struct {
	SegmentName           string `json:"segmentName"`
	AdvertiseOnPremRoutes bool   `json:"advertiseOnPremRoutes,omitempty"`
	DisableInternetExit   bool   `json:"disableInternetExit,omitempty"`
}

type ConnectorLumenIntelligentGatewayInstance struct {
	Id              int    `json:"id,omitempty"` // sent back on PUT to keep an existing instance
	Name            string `json:"name"`
	OnRampRegion    string `json:"onRampRegion"`
	BandwidthInMbps int    `json:"bandwidthInMbps,omitempty"` // RESPONSE ONLY
}

// NewConnectorLumenIntelligentGateway new Lumen Intelligent Gateway connector
func NewConnectorLumenIntelligentGateway(ac *AlkiraClient) *AlkiraAPI[ConnectorLumenIntelligentGateway] {
	uri := fmt.Sprintf("%s/tenantnetworks/%s/lumen-intelligent-gateway-connectors", ac.URI, ac.TenantNetworkId)
	api := &AlkiraAPI[ConnectorLumenIntelligentGateway]{ac, uri, true}
	return api
}
