package alkira

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const gcpDedicatedInterconnectNoChange = "a GCP Dedicated Interconnect cannot be changed; delete it and order a new one"

var gcpDedicatedInterconnectArguments = []string{"name", "description", "location", "link_type", "customer_name", "noc_contact_email"}

func resourceAlkiraGcpDedicatedInterconnect() *schema.Resource {
	return &schema.Resource{
		Description:   "Order a GCP Dedicated Interconnect circuit. Create returns as soon as the order is accepted; it does not wait for the circuit to become `ACTIVE`. A circuit cannot be changed after it is ordered.",
		CreateContext: resourceGcpDedicatedInterconnectCreate,
		ReadContext:   resourceGcpDedicatedInterconnectRead,
		UpdateContext: resourceGcpDedicatedInterconnectUpdate,
		DeleteContext: resourceGcpDedicatedInterconnectDelete,
		Importer:      &schema.ResourceImporter{StateContext: importWithReadValidation(resourceGcpDedicatedInterconnectRead)},
		// No argument is ForceNew: a replace would delete an ACTIVE circuit and place an order that takes weeks.
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			if d.Id() != "" && d.HasChanges(gcpDedicatedInterconnectArguments...) {
				return errors.New(gcpDedicatedInterconnectNoChange)
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"name":                {Type: schema.TypeString, Required: true, Description: "Name of the circuit."},
			"description":         {Type: schema.TypeString, Optional: true, Description: "Description of the circuit."},
			"location":            {Type: schema.TypeString, Required: true, Description: "The Google facility where the circuit is ordered, for example `sjc-zone1-6`."},
			"link_type":           {Type: schema.TypeString, Required: true, ValidateFunc: validation.StringInSlice([]string{"ETHERNET_10G_LR", "ETHERNET_100G_LR"}, false), Description: "Speed of the link: `ETHERNET_10G_LR` or `ETHERNET_100G_LR`."},
			"customer_name":       {Type: schema.TypeString, Required: true, Description: "The legal name that Google prints on the letter of authorization (LOA-CFA)."},
			"noc_contact_email":   {Type: schema.TypeString, Required: true, Description: "Google emails the letter of authorization (LOA-CFA) to this address."},
			"state":               {Type: schema.TypeString, Computed: true, Description: "State of the circuit: `PENDING`, `ORDERED`, `AWAITING_CROSS_CONNECT`, `ACTIVE`, `FAILED` or `DELETING`."},
			"failure_reason":      {Type: schema.TypeString, Computed: true, Description: "Why the circuit is `FAILED`."},
			"availability_zone":   {Type: schema.TypeString, Computed: true, Description: "The zone of the facility."},
			"google_reference_id": {Type: schema.TypeString, Computed: true, Description: "Google's reference for the circuit."},
			"circuits": {Type: schema.TypeList, Computed: true, Description: "The physical links of the circuit, once Google has assigned the port.", Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"google_circuit_id": {Type: schema.TypeString, Computed: true, Description: "Google's id for the link."},
				"google_demarc_id":  {Type: schema.TypeString, Computed: true, Description: "Where the cross-connect lands."},
			}}},
			"google_ip_address": {Type: schema.TypeString, Computed: true, Description: "Google's address for its ping test of the link."},
			"peer_ip_address":   {Type: schema.TypeString, Computed: true, Description: "Your address for Google's ping test of the link."},
			"billing_starts_by": {Type: schema.TypeString, Computed: true, Description: "When Google starts billing for the circuit, in epoch milliseconds. Empty until Google has accepted the order."},
		},
	}
}

func gcpDedicatedInterconnectRequest(d *schema.ResourceData) *alkira.GcpDedicatedInterconnect {
	return &alkira.GcpDedicatedInterconnect{
		Name:            d.Get("name").(string),
		Description:     d.Get("description").(string),
		Location:        d.Get("location").(string),
		LinkType:        d.Get("link_type").(string),
		CustomerName:    d.Get("customer_name").(string),
		NocContactEmail: d.Get("noc_contact_email").(string),
	}
}

func setGcpDedicatedInterconnect(d *schema.ResourceData, circuit *alkira.GcpDedicatedInterconnect) diag.Diagnostics {
	circuits := make([]map[string]interface{}, len(circuit.Circuits))
	for i, c := range circuit.Circuits {
		circuits[i] = map[string]interface{}{"google_circuit_id": c.GoogleCircuitId, "google_demarc_id": c.GoogleDemarcId}
	}
	testIps := alkira.GcpDedicatedInterconnectTestIps{}
	if circuit.TestIps != nil {
		testIps = *circuit.TestIps
	}
	// A string, because an int is 32 bits on the 386 and arm builds.
	billingStartsBy := ""
	if circuit.BillingStartsBy != 0 {
		billingStartsBy = strconv.FormatInt(circuit.BillingStartsBy, 10)
	}
	for key, value := range map[string]interface{}{
		"name": circuit.Name, "description": circuit.Description, "location": circuit.Location, "link_type": circuit.LinkType,
		"customer_name": circuit.CustomerName, "noc_contact_email": circuit.NocContactEmail, "state": circuit.State,
		"failure_reason": circuit.FailureReason, "availability_zone": circuit.AvailabilityZone,
		"google_reference_id": circuit.GoogleReferenceId, "circuits": circuits, "google_ip_address": testIps.GoogleIpAddress,
		"peer_ip_address": testIps.PeerIpAddress, "billing_starts_by": billingStartsBy,
	} {
		if err := d.Set(key, value); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func resourceGcpDedicatedInterconnectCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	circuit, _, err, _, _ := alkira.NewGcpDedicatedInterconnect(m.(*alkira.AlkiraClient)).Create(gcpDedicatedInterconnectRequest(d))
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(circuit.Id.String())
	return setGcpDedicatedInterconnect(d, circuit)
}

func resourceGcpDedicatedInterconnectRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	circuit, _, err := alkira.NewGcpDedicatedInterconnect(m.(*alkira.AlkiraClient)).GetById(d.Id())
	if err != nil {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "FAILED TO GET RESOURCE",
			Detail:   fmt.Sprintf("%s", err),
		}}
	}
	return setGcpDedicatedInterconnect(d, circuit)
}

// The SDK needs an update, because no argument is ForceNew. The CustomizeDiff fails the plan before this is reached.
func resourceGcpDedicatedInterconnectUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	return diag.Errorf(gcpDedicatedInterconnectNoChange)
}

func resourceGcpDedicatedInterconnectDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	_, err, _, _ := alkira.NewGcpDedicatedInterconnect(m.(*alkira.AlkiraClient)).Delete(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}
