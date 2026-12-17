package alkira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	ctymsgpack "github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const infobloxTypeName = "alkira_service_infoblox"

// infobloxAnycastReadHandler serves a service whose anycast ips and backup
// CXPs are returned in the given order.
func infobloxAnycastReadHandler(t *testing.T, ips, backupCxps []string) func(*http.Request) (int, string) {
	t.Helper()
	ipsJSON, err := json.Marshal(ips)
	require.NoError(t, err)
	cxpJSON, err := json.Marshal(backupCxps)
	require.NoError(t, err)

	return func(req *http.Request) (int, string) {
		switch {
		case req.Method == "GET" && req.URL.Path == "/tenantnetworks/1/infoblox-services/992":
			return 200, fmt.Sprintf(`{"id":992,"name":"ib","cxp":"US-WEST","size":"SMALL",`+
				`"segments":["segment1"],"anyCast":{"enabled":true,"ips":%s,"backupCxps":%s},`+
				`"gridMaster":{"name":"Infoblox","gridMasterCredentialId":"cred-gm",`+
				`"sharedSecretCredentialId":"cred-ss"},`+
				`"instances":[{"id":1979,"hostName":"ib1.localdomain","credentialId":"cred-i"}]}`,
				ipsJSON, cxpJSON)
		case req.Method == "GET" && strings.HasPrefix(req.URL.Path, "/tenantnetworks/1/segments"):
			return 200, `[{"id":1,"name":"segment1"}]`
		default:
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			return 500, ""
		}
	}
}

// infobloxStateFromAPI runs the real Read against the mock API and returns the
// resulting instance state.
func infobloxStateFromAPI(t *testing.T, ips, backupCxps []string) *terraform.InstanceState {
	t.Helper()
	r := Provider().ResourcesMap[infobloxTypeName]
	d := schema.TestResourceDataRaw(t, r.Schema, nil)
	d.SetId("992")

	c := mcgwConnectorClient(t, infobloxAnycastReadHandler(t, ips, backupCxps))
	diags := resourceInfobloxRead(context.Background(), d, c)
	require.False(t, diags.HasError(), "%v", diags)

	st := d.State()
	require.NotNil(t, st)
	return st
}

// infobloxAnycastConfig is a configuration whose anycast block lists the given
// ips and backup CXPs, in the order given.
func infobloxAnycastConfig(ips, backupCxps []interface{}) *terraform.ResourceConfig {
	return terraform.NewResourceConfigRaw(map[string]interface{}{
		"anycast": []interface{}{
			map[string]interface{}{
				"enabled":     true,
				"ips":         ips,
				"backup_cxps": backupCxps,
			},
		},
	})
}

func anycastDiffKeys(diff *terraform.InstanceDiff) []string {
	var keys []string
	if diff == nil {
		return keys
	}
	for k := range diff.Attributes {
		if strings.HasPrefix(k, "anycast.") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func TestInfobloxAnycastReadOrderProducesNoDiff(t *testing.T) {
	st := infobloxStateFromAPI(t,
		[]string{"10.2.0.1", "10.1.0.1"},
		[]string{"US-WEST", "US-EAST"})

	cfg := infobloxAnycastConfig(
		[]interface{}{"10.1.0.1", "10.2.0.1"},
		[]interface{}{"US-EAST", "US-WEST"})

	r := Provider().ResourcesMap[infobloxTypeName]
	c := mcgwConnectorClient(t, func(req *http.Request) (int, string) {
		t.Fatalf("unexpected request during plan: %s %s", req.Method, req.URL.Path)
		return 500, ""
	})
	diff, err := r.Diff(context.Background(), st, cfg, c)
	require.NoError(t, err)
	assert.Empty(t, anycastDiffKeys(diff), "reordered anycast lists must not produce a diff")
}

func TestInfobloxAnycastChangedIpProducesDiff(t *testing.T) {
	st := infobloxStateFromAPI(t,
		[]string{"10.2.0.1", "10.1.0.1"},
		[]string{"US-WEST", "US-EAST"})

	cfg := infobloxAnycastConfig(
		[]interface{}{"10.1.0.1", "10.2.0.9"},
		[]interface{}{"US-EAST", "US-WEST"})

	r := Provider().ResourcesMap[infobloxTypeName]
	c := mcgwConnectorClient(t, func(req *http.Request) (int, string) {
		t.Fatalf("unexpected request during plan: %s %s", req.Method, req.URL.Path)
		return 500, ""
	})
	diff, err := r.Diff(context.Background(), st, cfg, c)
	require.NoError(t, err)
	assert.NotEmpty(t, anycastDiffKeys(diff), "a changed anycast ip must produce an anycast diff")
}

// infobloxV0StateJSON is a V0 state document for a service with one anycast
// block, with every attribute written out.
const infobloxV0StateJSON = `{
  "id": "992",
  "allow_list_id": null,
  "anycast": [{"enabled": true, "ips": ["10.2.0.1", "10.1.0.1"], "backup_cxps": ["US-WEST", "US-EAST"]}],
  "billing_tag_ids": null,
  "cxp": "US-WEST",
  "description": null,
  "global_cidr_list_id": 42,
  "grid_master": [],
  "instance": [{
    "anycast_enabled": false,
    "id": 1979,
    "credential_id": "cred-i",
    "hostname": "ib1.localdomain",
    "model": "TE-V825",
    "password": null,
    "platform": "NIOS",
    "join_token": null,
    "type": "MASTER",
    "version": "9.0.3"
  }],
  "license_type": "BRING_YOUR_OWN",
  "name": "ib",
  "provision_state": null,
  "segment_ids": ["1"],
  "service_group_id": null,
  "service_group_implicit_group_id": null,
  "service_group_name": "ib-sg",
  "shared_secret": null,
  "shared_secret_credential_id": "cred-ss",
  "size": "SMALL"
}`

// ctyStrings returns the sorted string elements of a list or set value.
func ctyStrings(t *testing.T, v cty.Value) []string {
	t.Helper()
	if v.IsNull() {
		return nil
	}
	var out []string
	for it := v.ElementIterator(); it.Next(); {
		_, e := it.Element()
		out = append(out, e.AsString())
	}
	sort.Strings(out)
	return out
}

func TestInfobloxStateUpgradeV0ThroughProviderServer(t *testing.T) {
	server := schema.NewGRPCProviderServer(Provider())
	ty := Provider().ResourcesMap[infobloxTypeName].CoreConfigSchema().ImpliedType()

	resp, err := server.UpgradeResourceState(context.Background(), &tfprotov5.UpgradeResourceStateRequest{
		TypeName: infobloxTypeName,
		Version:  0,
		RawState: &tfprotov5.RawState{JSON: []byte(infobloxV0StateJSON)},
	})
	require.NoError(t, err)
	require.Empty(t, resp.Diagnostics, "upgrade must not return error diagnostics")
	require.NotNil(t, resp.UpgradedState)

	v, err := ctymsgpack.Unmarshal(resp.UpgradedState.MsgPack, ty)
	require.NoError(t, err)

	assert.Equal(t, "ib", v.GetAttr("name").AsString())
	assert.Equal(t, "US-WEST", v.GetAttr("cxp").AsString())
	assert.Equal(t, "cred-ss", v.GetAttr("shared_secret_credential_id").AsString())
	cidrList, _ := v.GetAttr("global_cidr_list_id").AsBigFloat().Int64()
	assert.Equal(t, int64(42), cidrList)

	anycast := v.GetAttr("anycast")
	require.Equal(t, 1, anycast.LengthInt())
	var block cty.Value
	for it := anycast.ElementIterator(); it.Next(); {
		_, block = it.Element()
	}
	assert.True(t, block.GetAttr("enabled").True())
	assert.Equal(t, []string{"10.1.0.1", "10.2.0.1"}, ctyStrings(t, block.GetAttr("ips")))
	assert.Equal(t, []string{"US-EAST", "US-WEST"}, ctyStrings(t, block.GetAttr("backup_cxps")))
}
