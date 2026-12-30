package alkira

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	client "github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func gcpDedicatedInterconnectValues() map[string]interface{} {
	return map[string]interface{}{"name": "c1", "description": "primary", "location": "sjc-zone1-6",
		"link_type": "ETHERNET_10G_LR", "customer_name": "Example Corp", "noc_contact_email": "noc@example.com"}
}

func TestGcpDedicatedInterconnectCreateSendsTheArgumentsAndDoesNotWait(t *testing.T) {
	r := Provider().ResourcesMap["alkira_gcp_dedicated_interconnect"]
	calls := 0
	c := retryablehttp.NewClient()
	c.Logger = nil
	c.RetryMax = 0
	c.HTTPClient.Transport = mcgwTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != "POST" || req.URL.Path != "/tenantnetworks/1/gcp-dedicated-interconnects" {
			t.Errorf("unexpected call: %s %s", req.Method, req.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := map[string]interface{}{"name": "c1", "description": "primary", "location": "sjc-zone1-6",
			"linkType": "ETHERNET_10G_LR", "customerName": "Example Corp", "nocContactEmail": "noc@example.com"}
		if len(body) != len(want) {
			t.Errorf("unexpected request: %v", body)
		}
		for k, v := range want {
			if body[k] != v {
				t.Errorf("%s = %v", k, body[k])
			}
		}
		response := `{"id":12,"name":"c1","description":"primary","location":"sjc-zone1-6","linkType":"ETHERNET_10G_LR",` +
			`"customerName":"Example Corp","nocContactEmail":"noc@example.com","state":"ORDERED","availabilityZone":"zone1",` +
			`"googleReferenceId":"ref-1","circuits":[{"googleCircuitId":"circuit-1","googleDemarcId":"demarc-1"}],` +
			`"testIps":{"googleIpAddress":"169.254.0.1/29","peerIpAddress":"169.254.0.2/29"},"billingStartsBy":1769817600000}`
		return &http.Response{StatusCode: 201, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response)), Request: req}, nil
	})
	d := schema.TestResourceDataRaw(t, r.Schema, gcpDedicatedInterconnectValues())
	diags := r.CreateContext(context.Background(), d, &client.AlkiraClient{Client: c, URI: "https://example.invalid", TenantNetworkId: "1"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if calls != 1 {
		t.Fatalf("calls = %d", calls)
	}
	for k, v := range map[string]interface{}{"state": "ORDERED", "availability_zone": "zone1", "google_reference_id": "ref-1",
		"circuits.0.google_circuit_id": "circuit-1", "circuits.0.google_demarc_id": "demarc-1",
		"google_ip_address": "169.254.0.1/29", "peer_ip_address": "169.254.0.2/29", "billing_starts_by": "1769817600000"} {
		if d.Get(k) != v {
			t.Errorf("%s = %v", k, d.Get(k))
		}
	}
	if d.Id() != "12" {
		t.Errorf("id = %s", d.Id())
	}
}

func TestGcpDedicatedInterconnectPlanFailsForAChangedArgumentOnly(t *testing.T) {
	r := Provider().ResourcesMap["alkira_gcp_dedicated_interconnect"]
	if _, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(gcpDedicatedInterconnectValues()), nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	existing := schema.TestResourceDataRaw(t, r.Schema, gcpDedicatedInterconnectValues())
	existing.SetId("12")
	if _, err := r.Diff(context.Background(), existing.State(), terraform.NewResourceConfigRaw(gcpDedicatedInterconnectValues()), nil); err != nil {
		t.Fatalf("unchanged: %v", err)
	}
	for _, argument := range gcpDedicatedInterconnectArguments {
		values := gcpDedicatedInterconnectValues()
		values[argument] = "ETHERNET_100G_LR"
		_, err := r.Diff(context.Background(), existing.State(), terraform.NewResourceConfigRaw(values), nil)
		if err == nil || err.Error() != gcpDedicatedInterconnectNoChange {
			t.Errorf("%s: err = %v", argument, err)
		}
	}
}
