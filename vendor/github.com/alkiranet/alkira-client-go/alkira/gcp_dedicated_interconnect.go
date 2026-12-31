// Copyright (C) 2026 Alkira Inc. All Rights Reserved.

package alkira

import (
	"encoding/json"
	"fmt"
)

// GcpDedicatedInterconnect is a GCP Dedicated Interconnect circuit that Alkira
// orders from Google for a tenant network. The API has no update: every field
// the customer writes is fixed once the circuit is ordered.
type GcpDedicatedInterconnect struct {
	Name                    string                               `json:"name"`
	Description             string                               `json:"description,omitempty"`
	Location                string                               `json:"location"`
	LinkType                string                               `json:"linkType"`
	CustomerName            string                               `json:"customerName"`
	NocContactEmail         string                               `json:"nocContactEmail"`
	Id                      json.Number                          `json:"id,omitempty"`                      // RESPONSE ONLY
	State                   string                               `json:"state,omitempty"`                   // RESPONSE ONLY
	FailureReason           string                               `json:"failureReason,omitempty"`           // RESPONSE ONLY
	AvailabilityZone        string                               `json:"availabilityZone,omitempty"`        // RESPONSE ONLY
	GoogleName              string                               `json:"googleName,omitempty"`              // RESPONSE ONLY
	GoogleReferenceId       string                               `json:"googleReferenceId,omitempty"`       // RESPONSE ONLY
	GoogleState             string                               `json:"googleState,omitempty"`             // RESPONSE ONLY
	GoogleOperationalStatus string                               `json:"googleOperationalStatus,omitempty"` // RESPONSE ONLY
	Circuits                []GcpDedicatedInterconnectCircuit    `json:"circuits,omitempty"`                // RESPONSE ONLY
	TestIps                 *GcpDedicatedInterconnectTestIps     `json:"testIps,omitempty"`                 // RESPONSE ONLY
	Diagnostics             *GcpDedicatedInterconnectDiagnostics `json:"diagnostics,omitempty"`             // RESPONSE ONLY
	OrderedAt               int64                                `json:"orderedAt,omitempty"`               // RESPONSE ONLY, epoch milliseconds
	BillingStartsBy         int64                                `json:"billingStartsBy,omitempty"`         // RESPONSE ONLY, epoch milliseconds
	ActiveAt                int64                                `json:"activeAt,omitempty"`                // RESPONSE ONLY, epoch milliseconds
	LastSyncedAt            int64                                `json:"lastSyncedAt,omitempty"`            // RESPONSE ONLY, epoch milliseconds
}

type GcpDedicatedInterconnectCircuit struct {
	GoogleCircuitId string `json:"googleCircuitId,omitempty"`
	GoogleDemarcId  string `json:"googleDemarcId,omitempty"` // where the cross-connect lands
}

// GcpDedicatedInterconnectTestIps are for Google's ping test only.
type GcpDedicatedInterconnectTestIps struct {
	GoogleIpAddress string `json:"googleIpAddress,omitempty"`
	PeerIpAddress   string `json:"peerIpAddress,omitempty"`
}

type GcpDedicatedInterconnectDiagnostics struct {
	ReceivingOpticalPower    *GcpDedicatedInterconnectOpticalPower `json:"receivingOpticalPower,omitempty"`
	TransmittingOpticalPower *GcpDedicatedInterconnectOpticalPower `json:"transmittingOpticalPower,omitempty"`
	LacpState                string                                `json:"lacpState,omitempty"`
	CheckedAt                int64                                 `json:"checkedAt,omitempty"` // epoch milliseconds
}

type GcpDedicatedInterconnectOpticalPower struct {
	Value *float64 `json:"value,omitempty"` // a pointer, because 0 is a real reading
	State string   `json:"state,omitempty"`
}

// NewGcpDedicatedInterconnect new GCP Dedicated Interconnect. A circuit is not
// part of a provision request. The API has no update and no name filter, so
// only Create, GetById and Delete work against it.
func NewGcpDedicatedInterconnect(ac *AlkiraClient) *AlkiraAPI[GcpDedicatedInterconnect] {
	uri := fmt.Sprintf("%s/tenantnetworks/%s/gcp-dedicated-interconnects", ac.URI, ac.TenantNetworkId)
	api := &AlkiraAPI[GcpDedicatedInterconnect]{ac, uri, false}
	return api
}
