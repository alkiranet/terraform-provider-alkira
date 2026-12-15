package alkira

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func infobloxImportConfig(sharedSecret, gmPassword, instancePassword string) map[string]interface{} {
	return map[string]interface{}{
		"name":          "ib",
		"cxp":           "US-WEST",
		"size":          "SMALL",
		"license_type":  "BRING_YOUR_OWN",
		"segment_ids":   []interface{}{"1"},
		"shared_secret": sharedSecret,
		"anycast":       []interface{}{map[string]interface{}{"enabled": false}},
		"grid_master": []interface{}{map[string]interface{}{
			"name": "Infoblox", "username": "admin", "password": gmPassword,
		}},
		"instance": []interface{}{map[string]interface{}{
			"hostname": "ib1.localdomain", "type": "MASTER", "model": "TE-V825",
			"version": "9.0.3", "password": instancePassword,
		}},
	}
}

// infobloxImportState is the state after an import: Read sets the credential
// ids but the API returns no secret. withSecrets adds the secrets an apply
// would have written.
func infobloxImportState(withSecrets bool) map[string]string {
	s := map[string]string{
		"id":                          "992",
		"name":                        "ib",
		"shared_secret_credential_id": "cred-ss",
		"grid_master.#":               "1",
		"grid_master.0.name":          "Infoblox",
		"grid_master.0.credential_id": "cred-gm",
		"instance.#":                  "1",
		"instance.0.id":               "1979",
		"instance.0.hostname":         "ib1.localdomain",
		"instance.0.type":             "MASTER",
		"instance.0.model":            "TE-V825",
		"instance.0.version":          "9.0.3",
		"instance.0.credential_id":    "cred-i",
	}
	if withSecrets {
		s["shared_secret"] = "test-value-ss"
		s["grid_master.0.username"] = "admin"
		s["grid_master.0.password"] = "test-value-gm"
		s["instance.0.password"] = "test-value-i"
	}
	return s
}

var infobloxSecretKeys = []string{
	"shared_secret",
	"grid_master.0.username",
	"grid_master.0.password",
	"instance.0.password",
}

func infobloxDiffKeys(t *testing.T, state map[string]string, config map[string]interface{}) map[string]bool {
	t.Helper()
	r := Provider().ResourcesMap["alkira_service_infoblox"]
	require.NotNil(t, r)

	diff, err := r.Diff(context.Background(),
		&terraform.InstanceState{ID: state["id"], Attributes: state},
		terraform.NewResourceConfigRaw(config), &alkira.AlkiraClient{})
	require.NoError(t, err)

	changed := map[string]bool{}
	if diff != nil {
		for k := range diff.Attributes {
			changed[k] = true
		}
	}
	return changed
}

// AK-78888: after an import the secrets are empty in state, but the plan
// must not show them as changed.
func TestInfobloxImportPlansNoSecretChange(t *testing.T) {
	changed := infobloxDiffKeys(t, infobloxImportState(false),
		infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i"))

	for _, k := range infobloxSecretKeys {
		assert.False(t, changed[k], "diff on %s", k)
	}
}

// A secret that is in state (written by an apply) still plans a change.
func TestInfobloxSecretChangeAfterApplyIsPlanned(t *testing.T) {
	changed := infobloxDiffKeys(t, infobloxImportState(true),
		infobloxImportConfig("test-value-ss-2", "test-value-gm-2", "test-value-i-2"))

	for _, k := range infobloxSecretKeys {
		if k == "grid_master.0.username" {
			continue
		}
		assert.True(t, changed[k], "no diff on %s", k)
	}
}

// A new instance has no credential yet, so its password is planned.
func TestInfobloxNewInstancePasswordIsPlanned(t *testing.T) {
	config := infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i")
	config["instance"] = append(config["instance"].([]interface{}), map[string]interface{}{
		"hostname": "ib2.localdomain", "type": "MEMBER", "model": "TE-V825",
		"version": "9.0.3", "password": "test-value-i2",
	})

	changed := infobloxDiffKeys(t, infobloxImportState(false), config)
	assert.True(t, changed["instance.1.password"])
}

// A replaced instance at index 0 gets the old instance's credential_id by
// position, but it is a new instance: its password is planned.
func TestInfobloxReplacedInstancePasswordIsPlanned(t *testing.T) {
	config := infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i")
	config["instance"] = []interface{}{map[string]interface{}{
		"hostname": "ib9.localdomain", "type": "MASTER", "model": "TE-V825",
		"version": "9.0.3", "password": "test-value-i9",
	}}

	changed := infobloxDiffKeys(t, infobloxImportState(false), config)
	assert.True(t, changed["instance.0.password"])
}

// An instance inserted before an imported one shifts it to index 1. Neither
// index keeps its hostname, so both secrets are planned.
func TestInfobloxInsertedInstancePasswordIsPlanned(t *testing.T) {
	config := infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i")
	config["instance"] = append([]interface{}{map[string]interface{}{
		"hostname": "ib0.localdomain", "type": "MEMBER", "model": "TE-V825",
		"version": "9.0.3", "password": "test-value-i0",
	}}, config["instance"].([]interface{})...)

	changed := infobloxDiffKeys(t, infobloxImportState(false), config)
	assert.True(t, changed["instance.0.password"])
	assert.True(t, changed["instance.1.password"])
}

// A replaced NIOS_X instance plans its join_token.
func TestInfobloxReplacedInstanceJoinTokenIsPlanned(t *testing.T) {
	state := infobloxImportState(false)
	state["instance.0.platform"] = "NIOS_X"
	config := infobloxImportConfig("test-value-ss", "test-value-gm", "")
	config["instance"] = []interface{}{map[string]interface{}{
		"hostname": "ib9.localdomain", "platform": "NIOS_X",
		"version": "9.0.3", "join_token": "test-value-jt",
	}}

	changed := infobloxDiffKeys(t, state, config)
	assert.True(t, changed["instance.0.join_token"])
}

// An imported NIOS_X instance with its hostname unchanged plans no join_token.
func TestInfobloxImportPlansNoJoinTokenChange(t *testing.T) {
	state := infobloxImportState(false)
	state["instance.0.platform"] = "NIOS_X"
	config := infobloxImportConfig("test-value-ss", "test-value-gm", "")
	config["instance"] = []interface{}{map[string]interface{}{
		"hostname": "ib1.localdomain", "platform": "NIOS_X", "type": "MASTER",
		"model": "TE-V825", "version": "9.0.3", "join_token": "test-value-jt",
	}}

	changed := infobloxDiffKeys(t, state, config)
	assert.False(t, changed["instance.0.join_token"])
}

// A changed shared secret makes shared_secret_credential_id unknown in the
// plan, since the apply creates a new credential.
func TestInfobloxSharedSecretChangeMarksCredentialIdComputed(t *testing.T) {
	r := Provider().ResourcesMap["alkira_service_infoblox"]
	state := infobloxImportState(true)
	diff, err := r.Diff(context.Background(),
		&terraform.InstanceState{ID: state["id"], Attributes: state},
		terraform.NewResourceConfigRaw(infobloxImportConfig("test-value-ss-2", "test-value-gm", "test-value-i")),
		&alkira.AlkiraClient{})
	require.NoError(t, err)
	require.NotNil(t, diff)
	attr := diff.Attributes["shared_secret_credential_id"]
	require.NotNil(t, attr)
	assert.True(t, attr.NewComputed)
}

// An imported service with an unchanged config keeps the credential id known.
func TestInfobloxImportKeepsCredentialIdKnown(t *testing.T) {
	changed := infobloxDiffKeys(t, infobloxImportState(false),
		infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i"))
	assert.False(t, changed["shared_secret_credential_id"])
}

// A service without a shared secret credential plans the shared secret.
func TestInfobloxSharedSecretWithoutCredentialIsPlanned(t *testing.T) {
	state := infobloxImportState(false)
	delete(state, "shared_secret_credential_id")

	changed := infobloxDiffKeys(t, state, infobloxImportConfig("test-value-ss", "test-value-gm", "test-value-i"))
	assert.True(t, changed["shared_secret"])
}

// infobloxRequestClient answers the segment lookup. created counts the
// credentials created.
func infobloxRequestClient(t *testing.T, created *int) *alkira.AlkiraClient {
	return mcgwConnectorClient(t, func(req *http.Request) (int, string) {
		switch {
		case req.Method == "GET" && req.URL.Path == "/tenantnetworks/1/segments/1":
			return 200, `{"id":1,"name":"segment1"}`
		case req.Method == "POST" && strings.HasPrefix(req.URL.Path, "/api/credentials/"):
			*created++
			return 201, `{"id":"cred-new"}`
		default:
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			return 500, ""
		}
	})
}

func infobloxResourceData(t *testing.T, state map[string]string) *schema.ResourceData {
	t.Helper()
	r := Provider().ResourcesMap["alkira_service_infoblox"]
	d := r.Data(&terraform.InstanceState{ID: state["id"], Attributes: state})
	require.NoError(t, d.Set("segment_ids", []interface{}{"1"}))
	require.NoError(t, d.Set("anycast", []interface{}{map[string]interface{}{"enabled": false}}))
	return d
}

// AK-78888: an update after an import keeps all existing credentials and
// does not create a credential with an empty secret.
func TestGenerateInfobloxRequestAfterImportKeepsCredentials(t *testing.T) {
	created := 0
	d := infobloxResourceData(t, infobloxImportState(false))

	request, err := generateInfobloxRequest(d, infobloxRequestClient(t, &created))
	require.NoError(t, err)

	assert.Equal(t, 0, created)
	assert.Equal(t, "cred-ss", request.GridMaster.SharedSecretCredentialId)
	assert.Equal(t, "cred-gm", request.GridMaster.GridMasterCredentialId)
	require.Len(t, request.Instances, 1)
	assert.Equal(t, "cred-i", request.Instances[0].CredentialId)
}

// An update with an unchanged shared secret keeps its credential.
func TestGenerateInfobloxRequestUnchangedSharedSecretKeepsCredential(t *testing.T) {
	created := 0
	d := infobloxResourceData(t, infobloxImportState(true))

	request, err := generateInfobloxRequest(d, infobloxRequestClient(t, &created))
	require.NoError(t, err)

	assert.Equal(t, 0, created)
	assert.Equal(t, "cred-ss", request.GridMaster.SharedSecretCredentialId)
}

// infobloxPlannedData is the ResourceData an apply of config over the
// applied state sees, so HasChange reflects the plan.
func infobloxPlannedData(t *testing.T, config map[string]interface{}) *schema.ResourceData {
	t.Helper()
	r := Provider().ResourcesMap["alkira_service_infoblox"]
	state := infobloxImportState(true)
	state["anycast.#"] = "1"
	stateObj := &terraform.InstanceState{ID: state["id"], Attributes: state}

	diff, err := r.Diff(context.Background(), stateObj,
		terraform.NewResourceConfigRaw(config), &alkira.AlkiraClient{})
	require.NoError(t, err)
	d, err := schema.InternalMap(r.Schema).Data(stateObj, diff)
	require.NoError(t, err)
	return d
}

// A changed shared secret gets a new credential.
func TestGenerateInfobloxRequestChangedSharedSecretCreatesCredential(t *testing.T) {
	created := 0
	d := infobloxPlannedData(t, infobloxImportConfig("test-value-ss-2", "test-value-gm", "test-value-i"))

	request, err := generateInfobloxRequest(d, infobloxRequestClient(t, &created))
	require.NoError(t, err)

	assert.Equal(t, 1, created)
	assert.Equal(t, "cred-new", request.GridMaster.SharedSecretCredentialId)
}

// A shared secret removed from the config is removed from the service, not
// replaced by the stored credential.
func TestGenerateInfobloxRequestRemovedSharedSecretClearsCredential(t *testing.T) {
	created := 0
	config := infobloxImportConfig("", "test-value-gm", "test-value-i")
	delete(config, "shared_secret")
	d := infobloxPlannedData(t, config)
	require.True(t, d.HasChange("shared_secret"))

	request, err := generateInfobloxRequest(d, infobloxRequestClient(t, &created))
	require.NoError(t, err)

	assert.Equal(t, 0, created)
	assert.Equal(t, "", request.GridMaster.SharedSecretCredentialId)
}

// AK-78888: Read stores the shared secret credential id so an imported
// service can suppress the shared_secret diff.
func TestInfobloxReadSetsSharedSecretCredentialId(t *testing.T) {
	r := Provider().ResourcesMap["alkira_service_infoblox"]
	d := schema.TestResourceDataRaw(t, r.Schema, nil)
	d.SetId("992")

	c := mcgwConnectorClient(t, func(req *http.Request) (int, string) {
		switch {
		case req.Method == "GET" && req.URL.Path == "/tenantnetworks/1/infoblox-services/992":
			return 200, `{"id":992,"name":"ib","cxp":"US-WEST","size":"SMALL",` +
				`"segments":["segment1"],"anyCast":{"enabled":false},` +
				`"gridMaster":{"name":"Infoblox","gridMasterCredentialId":"cred-gm",` +
				`"sharedSecretCredentialId":"cred-ss"},` +
				`"instances":[{"id":1979,"hostName":"ib1.localdomain","credentialId":"cred-i"}]}`
		case req.Method == "GET" && strings.HasPrefix(req.URL.Path, "/tenantnetworks/1/segments"):
			return 200, `[{"id":1,"name":"segment1"}]`
		default:
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
			return 500, ""
		}
	})

	diags := resourceInfobloxRead(context.Background(), d, c)
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, "cred-ss", d.Get("shared_secret_credential_id"))
	assert.Equal(t, "cred-gm", d.Get("grid_master.0.credential_id"))
	assert.Equal(t, "", d.Get("shared_secret"))
}
