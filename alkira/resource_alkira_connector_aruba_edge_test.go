package alkira

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectorArubaEdgeScaleGroupId(t *testing.T) {
	t.Run("omitted when empty", func(t *testing.T) {
		connector := alkira.ConnectorArubaEdge{
			Name: "test-connector",
			Cxp:  "US-EAST-2",
		}

		data, err := json.Marshal(connector)
		require.NoError(t, err)

		var m map[string]interface{}
		require.NoError(t, json.Unmarshal(data, &m))
		require.NotContains(t, m, "scaleGroupId", "scaleGroupId should be omitted when empty")
	})

	t.Run("included when set", func(t *testing.T) {
		connector := alkira.ConnectorArubaEdge{
			Name:         "test-connector",
			Cxp:          "US-EAST-2",
			ScaleGroupId: "sg-abc123",
		}

		data, err := json.Marshal(connector)
		require.NoError(t, err)

		var m map[string]interface{}
		require.NoError(t, json.Unmarshal(data, &m))
		require.Contains(t, m, "scaleGroupId", "scaleGroupId should be present when set")
		require.Equal(t, "sg-abc123", m["scaleGroupId"])
	})

	t.Run("round-trip marshal/unmarshal", func(t *testing.T) {
		original := alkira.ConnectorArubaEdge{
			Name:         "test-connector",
			Cxp:          "US-WEST-1",
			ScaleGroupId: "sg-xyz789",
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded alkira.ConnectorArubaEdge
		require.NoError(t, json.Unmarshal(data, &decoded))
		require.Equal(t, original.ScaleGroupId, decoded.ScaleGroupId)
	})
}

func TestArubaEdgeDefalteInstance(t *testing.T) {
	expectedInstances := generateNumArubaEdgeInstance(4)
	m := deflateArubaEdgeInstances(expectedInstances)

	for _, v := range m {
		require.Contains(t, v, "account_name")
		require.NotZero(t, v["account_name"])
		require.Contains(t, v, "credential_id")
		require.NotZero(t, v["credential_id"])
		require.Contains(t, v, "host_name")
		require.NotZero(t, v["host_name"])
		require.Contains(t, v, "id")
		require.NotZero(t, v["id"])
		require.Contains(t, v, "name")
		require.NotZero(t, v["name"])
		require.Contains(t, v, "site_tag")
		require.NotZero(t, v["site_tag"])
	}
}

//
// HELPERS
//

func generateNumArubaEdgeInstance(num int) []alkira.ArubaEdgeInstance {
	if num <= 0 {
		return nil
	}

	var instances []alkira.ArubaEdgeInstance
	for i := 1; i <= num; i++ {
		instances = append(instances, alkira.ArubaEdgeInstance{
			Id:           json.Number(strconv.Itoa(i)),
			AccountName:  "accountName" + strconv.Itoa(i),
			CredentialId: "credentialId" + strconv.Itoa(i),
			HostName:     "hostName" + strconv.Itoa(i),
			Name:         "name" + strconv.Itoa(i),
			SiteTag:      "siteTag" + strconv.Itoa(i),
		})
	}

	return instances
}

func TestArubaEdgeAllowListSchema(t *testing.T) {
	resourceSchema := resourceAlkiraConnectorArubaEdge().Schema

	t.Run("field exists and is Optional TypeSet of String", func(t *testing.T) {
		field, ok := resourceSchema["allow_list"]
		require.True(t, ok, "allow_list must be present in schema")
		assert.Equal(t, schema.TypeSet, field.Type)
		assert.True(t, field.Optional)
		assert.False(t, field.Required)

		elem, ok := field.Elem.(*schema.Schema)
		require.True(t, ok, "allow_list Elem must be a *schema.Schema")
		assert.Equal(t, schema.TypeString, elem.Type)
		assert.NotNil(t, elem.ValidateFunc, "allow_list elements must be validated")
	})
}

func TestArubaEdgeAllowListValidator(t *testing.T) {
	validate := resourceAlkiraConnectorArubaEdge().Schema["allow_list"].Elem.(*schema.Schema).ValidateFunc

	valid := []string{"10.0.0.0/24", "192.168.1.0/24", "10.0.0.5", "10.0.0.5/32"}
	for _, v := range valid {
		_, errs := validate(v, "allow_list")
		assert.Emptyf(t, errs, "expected %q to be accepted (IPv4 CIDR or IPv4 IP)", v)
	}

	invalid := []string{"not-an-ip", "10.0.0.0/33", "999.0.0.1", "2001:db8::/32", "::1", "::ffff:1.2.3.4", "10.0.0.5/24"}
	for _, v := range invalid {
		_, errs := validate(v, "allow_list")
		assert.NotEmptyf(t, errs, "expected %q to be rejected", v)
	}
}

func TestArubaEdgeAllowListExpand(t *testing.T) {
	t.Run("populated set produces expected slice", func(t *testing.T) {
		set := schema.NewSet(schema.HashString, []interface{}{
			"10.0.0.0/24", "10.0.0.5", "10.0.0.0/24",
		})
		got := convertTypeSetToStringList(set)
		assert.ElementsMatch(t, []string{"10.0.0.0/24", "10.0.0.5"}, got)
	})

	t.Run("empty set produces empty slice", func(t *testing.T) {
		set := schema.NewSet(schema.HashString, []interface{}{})
		got := convertTypeSetToStringList(set)
		assert.Empty(t, got)
	})
}

func TestArubaEdgeScaleGroupIdSchema(t *testing.T) {
	resourceSchema := resourceAlkiraConnectorArubaEdge().Schema

	t.Run("field exists in schema", func(t *testing.T) {
		_, ok := resourceSchema["scale_group_id"]
		assert.True(t, ok, "scale_group_id must be present in schema")
	})

	t.Run("field is Optional TypeString", func(t *testing.T) {
		field := resourceSchema["scale_group_id"]
		assert.Equal(t, schema.TypeString, field.Type)
		assert.True(t, field.Optional)
		assert.False(t, field.Required)
		assert.False(t, field.Computed)
	})
}

func TestArubaEdgeScaleGroupIdRequest(t *testing.T) {
	t.Run("ScaleGroupId populated when set", func(t *testing.T) {
		connector := alkira.ConnectorArubaEdge{
			ScaleGroupId: "sg-123",
		}
		assert.Equal(t, "sg-123", connector.ScaleGroupId)
	})

	t.Run("ScaleGroupId empty when not set", func(t *testing.T) {
		connector := alkira.ConnectorArubaEdge{}
		assert.Empty(t, connector.ScaleGroupId)
	})
}

type arubaEdgeCredentialTransport func(*http.Request) (*http.Response, error)

func (f arubaEdgeCredentialTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// arubaEdgeCredentialClient returns a client whose server accepts only credential creates.
// Any other request, such as a lookup of existing credentials, fails the test.
func arubaEdgeCredentialClient(t *testing.T, createdNames *[]string) *alkira.AlkiraClient {
	retryClient := retryablehttp.NewClient()
	retryClient.Logger = nil
	retryClient.RetryMax = 0
	retryClient.HTTPClient.Transport = arubaEdgeCredentialTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			return nil, io.EOF
		}
		raw, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		var payload struct {
			Name string `json:"name"`
		}
		require.NoError(t, json.Unmarshal(raw, &payload))
		*createdNames = append(*createdNames, payload.Name)
		body := `{"id":"new-credential-` + strconv.Itoa(len(*createdNames)) + `"}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	return &alkira.AlkiraClient{Client: retryClient, URI: "https://example.invalid"}
}

func arubaEdgeInstanceInput(name, credentialId string) []interface{} {
	return []interface{}{map[string]interface{}{
		"name":          name,
		"account_key":   "key-1",
		"credential_id": credentialId,
	}}
}

func TestExpandArubaEdgeInstancesCredentialName(t *testing.T) {
	var createdNames []string
	client := arubaEdgeCredentialClient(t, &createdNames)

	first, err := expandArubaEdgeInstances(arubaEdgeInstanceInput("aruba-1", ""), client)
	require.NoError(t, err)
	second, err := expandArubaEdgeInstances(arubaEdgeInstanceInput("aruba-1", ""), client)
	require.NoError(t, err)

	require.Len(t, createdNames, 2)
	assert.NotEqual(t, createdNames[0], createdNames[1], "same instance name gives different credential names")
	for _, name := range createdNames {
		assert.True(t, strings.HasPrefix(name, "aruba-1"))
		assert.Greater(t, len(name), len("aruba-1"))
	}
	assert.Equal(t, "new-credential-1", first[0].CredentialId, "a new credential is created each time, none is reused by name")
	assert.Equal(t, "new-credential-2", second[0].CredentialId)
}

func TestExpandArubaEdgeInstancesCredentialIdKept(t *testing.T) {
	var createdNames []string
	client := arubaEdgeCredentialClient(t, &createdNames)

	instances, err := expandArubaEdgeInstances(arubaEdgeInstanceInput("aruba-1", "existing-credential"), client)
	require.NoError(t, err)

	assert.Equal(t, "existing-credential", instances[0].CredentialId)
	assert.Empty(t, createdNames, "no credential is created when credential_id is already set")
}

func TestExpandArubaEdgeInstancesCredentialNameLength(t *testing.T) {
	var createdNames []string
	client := arubaEdgeCredentialClient(t, &createdNames)
	name := strings.Repeat("a", 256)

	_, err := expandArubaEdgeInstances(arubaEdgeInstanceInput(name, ""), client)
	require.NoError(t, err)

	require.Len(t, createdNames, 1)
	assert.LessOrEqual(t, len(createdNames[0]), 256, "credential names over 256 characters are rejected by credentials-java")
	assert.True(t, strings.HasPrefix(createdNames[0], strings.Repeat("a", 236)))
}
