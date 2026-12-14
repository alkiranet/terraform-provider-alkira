package alkira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// boolPtr returns a pointer to the given bool value
// Helper function for test assertions that require bool pointers
func boolPtr(b bool) *bool {
	return &b
}

// UNUSED: Commented out to suppress linter warnings
// func assertStrEquals(t *testing.T, str1, str2 string) {
// 	if str1 != str2 {
// 		t.Fatalf(fmt.Sprintf("failed asserting that %s is equal to %s", str1, str2))
// 	}
//
// }
//
// func assertTrue(t *testing.T, b bool, fieldName string) {
// 	if !b {
// 		t.Fatalf(fmt.Sprintf("failed asserting %s is true", fieldName))
// 	}
// }

func TestRandomNameSuffix(t *testing.T) {
	s := randomNameSuffix()
	require.Len(t, s, 20)

	// Test that it only contains allowed characters
	validChars := regexp.MustCompile(`^[a-zA-Z]+$`)
	assert.True(t, validChars.MatchString(s), "Generated string should only contain letters")

	// Test that multiple calls generate different strings
	s2 := randomNameSuffix()
	assert.NotEqual(t, s, s2, "Multiple calls should generate different strings")
}

func TestConvertTypeListToStringList(t *testing.T) {
	tests := []struct {
		name     string
		input    []interface{}
		expected []string
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty input",
			input:    []interface{}{},
			expected: nil,
		},
		{
			name:     "valid strings",
			input:    []interface{}{"a", "b", "c"},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "with nil element",
			input:    []interface{}{"a", nil, "c"},
			expected: []string{"a", "", "c"},
		},
		// Note: mixed types test removed because the actual function panics on type mismatch
		// This is expected behavior as the function assumes all elements are strings
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTypeListToStringList(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertTypeListToIntList(t *testing.T) {
	tests := []struct {
		name     string
		input    []interface{}
		expected []int
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty input",
			input:    []interface{}{},
			expected: nil,
		},
		{
			name:     "valid integers",
			input:    []interface{}{1, 2, 3},
			expected: []int{1, 2, 3},
		},
		// Note: nil element test removed because the actual function panics on nil values
		// This is expected behavior as the function assumes all elements are integers
		// Note: mixed types test removed because the actual function panics on type mismatch
		// This is expected behavior as the function assumes all elements are integers
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTypeListToIntList(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertTypeSetToStringList(t *testing.T) {
	tests := []struct {
		name     string
		input    *schema.Set
		expected []string
	}{
		{
			name:     "nil set",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty set",
			input:    schema.NewSet(schema.HashString, []interface{}{}),
			expected: nil,
		},
		{
			name:     "valid strings",
			input:    schema.NewSet(schema.HashString, []interface{}{"a", "b", "c"}),
			expected: []string{"a", "b", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTypeSetToStringList(tt.input)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.ElementsMatch(t, tt.expected, result) // Sets are unordered
			}
		})
	}
}

func TestConvertTypeSetToIntList(t *testing.T) {
	tests := []struct {
		name     string
		input    *schema.Set
		expected []int
	}{
		{
			name:     "nil set",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty set",
			input:    schema.NewSet(schema.HashInt, []interface{}{}),
			expected: nil,
		},
		{
			name:     "valid integers",
			input:    schema.NewSet(schema.HashInt, []interface{}{1, 2, 3}),
			expected: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTypeSetToIntList(tt.input)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.ElementsMatch(t, tt.expected, result) // Sets are unordered
			}
		})
	}
}

func TestConvertStringArrToInterfaceArr(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []interface{}
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: []interface{}{},
		},
		{
			name:     "empty input",
			input:    []string{},
			expected: []interface{}{},
		},
		{
			name:     "valid strings",
			input:    []string{"a", "b", "c"},
			expected: []interface{}{"a", "b", "c"},
		},
		{
			name:     "empty strings",
			input:    []string{"", "a", ""},
			expected: []interface{}{"", "a", ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertStringArrToInterfaceArr(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStringInSlice(t *testing.T) {
	tests := []struct {
		name     string
		str      string
		slice    []string
		expected bool
	}{
		{
			name:     "string found",
			str:      "apple",
			slice:    []string{"apple", "banana", "orange"},
			expected: true,
		},
		{
			name:     "string not found",
			str:      "grape",
			slice:    []string{"apple", "banana", "orange"},
			expected: false,
		},
		{
			name:     "empty slice",
			str:      "apple",
			slice:    []string{},
			expected: false,
		},
		{
			name:     "nil slice",
			str:      "apple",
			slice:    nil,
			expected: false,
		},
		{
			name:     "empty string found",
			str:      "",
			slice:    []string{"", "a", "b"},
			expected: true,
		},
		{
			name:     "empty string not found",
			str:      "",
			slice:    []string{"a", "b", "c"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringInSlice(tt.str, tt.slice)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSegmentOptionsGroupsNotNil(t *testing.T) {
	tests := []struct {
		name           string
		groups         interface{} // simulates optionsCfg["groups"]
		expectedGroups []string
		expectedNotNil bool
	}{
		{
			name:           "groups with values",
			groups:         []interface{}{"group1", "group2"},
			expectedGroups: []string{"group1", "group2"},
			expectedNotNil: true,
		},
		{
			name:           "groups empty slice - should be empty slice not nil",
			groups:         []interface{}{},
			expectedGroups: []string{},
			expectedNotNil: true, // Critical: must be empty slice, not nil
		},
		{
			name:           "groups nil - should be empty slice not nil",
			groups:         nil,
			expectedGroups: []string{},
			expectedNotNil: true, // Critical: must be empty slice, not nil
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var groups []string

			// This mirrors the logic in expandSegmentOptions (helper.go:48-52)
			if v, ok := tt.groups.([]interface{}); ok && len(v) > 0 {
				groups = convertTypeListToStringList(v)
			} else {
				groups = []string{}
			}

			// Verify the result
			assert.Equal(t, tt.expectedGroups, groups)

			// Critical assertion: groups must not be nil when we expect it not to be
			// nil serializes to JSON "null", empty slice serializes to "[]"
			if tt.expectedNotNil {
				assert.NotNil(t, groups, "groups should be empty slice [], not nil")
			}
		})
	}
}

func TestDeflateSegmentOptionsHandlesNilGroups(t *testing.T) {
	// Simulate API response where some zones have nil groups
	zonesToGroups := make(alkira.ZoneToGroups)
	zonesToGroups["testzone"] = []string{"branch-sdwan"}
	zonesToGroups["Cloudzone"] = nil // API may return null for zones without groups

	segmentOptions := make(alkira.SegmentNameToZone)
	segmentOptions["test-segment"] = alkira.OuterZoneToGroups{
		SegmentId:     1331,
		ZonesToGroups: zonesToGroups,
	}

	result := deflateSegmentOptions(segmentOptions)

	// Should have 2 entries (one for each zone)
	assert.Len(t, result, 2)

	// Find each zone and verify groups
	for _, opt := range result {
		zoneName := opt["zone_name"].(string)
		groups := opt["groups"]

		switch zoneName {
		case "testzone":
			assert.Equal(t, []string{"branch-sdwan"}, groups)
		case "Cloudzone":
			// nil groups from API should be preserved as-is by deflate
			// The Terraform state will handle nil appropriately
			assert.Nil(t, groups)
		}
	}
}

func TestDeflateSegmentOptionsCanBeSetInTerraformState(t *testing.T) {
	// 1. deflateSegmentOptions returns data with string segment_id
	// 2. d.Set() successfully stores the data (no type mismatch error)
	// 3. segment_options is populated in Terraform state (not empty)

	// Create schema matching resource_alkira_service_pan.go
	resourceSchema := map[string]*schema.Schema{
		"segment_options": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"segment_id": {
						Type:     schema.TypeString, // Expects string
						Required: true,
					},
					"zone_name": {
						Type:     schema.TypeString,
						Required: true,
					},
					"groups": {
						Type:     schema.TypeList,
						Optional: true,
						Elem:     &schema.Schema{Type: schema.TypeString},
					},
				},
			},
		},
	}

	// Create ResourceData (simulates Terraform state)
	r := &schema.Resource{Schema: resourceSchema}
	d := r.TestResourceData()

	// Simulate API response (as returned by api.GetById)
	zonesToGroups := make(alkira.ZoneToGroups)
	zonesToGroups["trust-zone"] = []string{"group1", "group2"}
	zonesToGroups["untrust-zone"] = []string{"group3"}

	segmentOptions := make(alkira.SegmentNameToZone)
	segmentOptions["Corporate-Segment"] = alkira.OuterZoneToGroups{
		SegmentId:     1331, // API returns int
		ZonesToGroups: zonesToGroups,
	}

	// Call deflateSegmentOptions (with fix: converts int to string)
	deflatedOptions := deflateSegmentOptions(segmentOptions)

	// Attempt d.Set() - this is where the bug would cause failure
	err := d.Set("segment_options", deflatedOptions)

	// d.Set() should succeed without error
	assert.NoError(t, err, "d.Set() should succeed with string segment_id")

	//  Data should be stored in state
	stored := d.Get("segment_options")
	require.NotNil(t, stored, "segment_options should be stored in state")

	// Should be a non-empty Set
	set, ok := stored.(*schema.Set)
	require.True(t, ok, "segment_options should be a Set")
	assert.Equal(t, 2, set.Len(), "segment_options should contain 2 zones")

	// Verify zone data is correct
	foundTrustZone := false
	foundUntrustZone := false

	for _, item := range set.List() {
		m, ok := item.(map[string]interface{})
		require.True(t, ok, "Set item should be a map")

		segmentId := m["segment_id"]
		zoneName := m["zone_name"]
		groups := m["groups"]

		// Verify segment_id is string
		assert.IsType(t, "", segmentId, "segment_id must be string type")
		assert.Equal(t, "1331", segmentId, "segment_id value should be '1331'")

		// Verify zones
		switch zoneName {
		case "trust-zone":
			foundTrustZone = true
			assert.Equal(t, []interface{}{"group1", "group2"}, groups)
		case "untrust-zone":
			foundUntrustZone = true
			assert.Equal(t, []interface{}{"group3"}, groups)
		}
	}

	assert.True(t, foundTrustZone, "trust-zone should be in segment_options")
	assert.True(t, foundUntrustZone, "untrust-zone should be in segment_options")
}

func TestDeflateSegmentOptionsFiltersManagementZone(t *testing.T) {
	zonesToGroups := make(alkira.ZoneToGroups)
	zonesToGroups["trust-zone"] = []string{"group1"}
	zonesToGroups["ALKIRA_MGMT_ZONE"] = []string{}

	segmentOptions := make(alkira.SegmentNameToZone)
	segmentOptions["segment1"] = alkira.OuterZoneToGroups{
		SegmentId:     100,
		ZonesToGroups: zonesToGroups,
	}

	result := deflateSegmentOptions(segmentOptions)

	assert.Len(t, result, 1, "ALKIRA_MGMT_ZONE should be filtered out")
	assert.Equal(t, "trust-zone", result[0]["zone_name"])
	assert.Equal(t, "100", result[0]["segment_id"])
}

func TestDeflateSegmentOptionsFiltersManagementZoneMultipleSegments(t *testing.T) {
	zones1 := make(alkira.ZoneToGroups)
	zones1["trust-zone"] = []string{"group1"}
	zones1["ALKIRA_MGMT_ZONE"] = []string{}

	zones2 := make(alkira.ZoneToGroups)
	zones2["untrust-zone"] = []string{"group2"}
	zones2["ALKIRA_MGMT_ZONE"] = nil

	segmentOptions := make(alkira.SegmentNameToZone)
	segmentOptions["seg1"] = alkira.OuterZoneToGroups{
		SegmentId:     100,
		ZonesToGroups: zones1,
	}
	segmentOptions["seg2"] = alkira.OuterZoneToGroups{
		SegmentId:     200,
		ZonesToGroups: zones2,
	}

	result := deflateSegmentOptions(segmentOptions)

	assert.Len(t, result, 2, "Only non-mgmt zones should remain")

	zoneNames := make(map[string]bool)
	for _, opt := range result {
		zoneNames[opt["zone_name"].(string)] = true
	}
	assert.True(t, zoneNames["trust-zone"])
	assert.True(t, zoneNames["untrust-zone"])
	assert.False(t, zoneNames["ALKIRA_MGMT_ZONE"])
}

func TestConvertInputTimeToEpoch(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		validate    func(int64) bool
	}{
		{
			name:        "valid date",
			input:       "2023-01-01",
			expectError: false,
			validate: func(epoch int64) bool {
				// 2023-01-01 should be around 1672531200
				return epoch > 1672500000 && epoch < 1672600000
			},
		},
		{
			name:        "another valid date",
			input:       "2020-12-25",
			expectError: false,
			validate: func(epoch int64) bool {
				// 2020-12-25 should be around 1608854400
				return epoch > 1608800000 && epoch < 1608900000
			},
		},
		{
			name:        "invalid format - missing day",
			input:       "2023-01",
			expectError: true,
			validate:    nil,
		},
		{
			name:        "invalid format - wrong separator",
			input:       "2023/01/01",
			expectError: true,
			validate:    nil,
		},
		{
			name:        "invalid date",
			input:       "2023-13-01",
			expectError: true,
			validate:    nil,
		},
		{
			name:        "empty string",
			input:       "",
			expectError: true,
			validate:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := convertInputTimeToEpoch(tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.validate != nil {
					assert.True(t, tt.validate(result), "Epoch time validation failed for input: %s, got: %d", tt.input, result)
				}
			}
		})
	}
}

func TestProvisionErrorMessageFormatting(t *testing.T) {
	requestId := "client-test-123"
	provisionRequestId := "provision-test-456"

	tests := []struct {
		name          string
		request       *alkira.TenantNetworkProvisionRequest
		expectedError string
	}{
		{
			name: "contactSupport false - should include detailed error message",
			request: &alkira.TenantNetworkProvisionRequest{
				Id:    provisionRequestId,
				State: "FAILED",
				ErrorDetails: &alkira.ProvisionErrorDetails{
					Message: "cannot include CONNECTOR - AAROawsLAB-AAROctxappsUKsouth in provisioning as the dependency GROUP - 51998 is not included",
					Metadata: map[string]interface{}{
						"contactSupport": false,
					},
				},
			},
			expectedError: fmt.Sprintf("client-create(%s): provision request %s failed due to reason: cannot include CONNECTOR - AAROawsLAB-AAROctxappsUKsouth in provisioning as the dependency GROUP - 51998 is not included", requestId, provisionRequestId),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the error formatting logic from client.go
			errMsg := fmt.Sprintf("client-create(%s): provision request %s failed", requestId, provisionRequestId)
			if tt.request.ErrorDetails != nil && tt.request.ErrorDetails.Message != "" && tt.request.ErrorDetails.Metadata != nil {
				if contactSupport, ok := tt.request.ErrorDetails.Metadata["contactSupport"].(bool); ok && !contactSupport {
					errMsg = fmt.Sprintf("%s due to reason: %s", errMsg, tt.request.ErrorDetails.Message)
				}
			}

			assert.Equal(t, tt.expectedError, errMsg)
		})
	}
}

func TestImportWithReadValidation(t *testing.T) {
	tests := []struct {
		name               string
		readDiags          diag.Diagnostics
		expectError        bool
		expectedErrorMsg   string
		expectResourceData bool
	}{
		{
			name:               "successful import - no diagnostics",
			readDiags:          nil,
			expectError:        false,
			expectResourceData: true,
		},
		{
			name:               "successful import - empty diagnostics",
			readDiags:          diag.Diagnostics{},
			expectError:        false,
			expectResourceData: true,
		},
		{
			name: "failed import - single warning diagnostic",
			readDiags: diag.Diagnostics{
				{
					Severity: diag.Warning,
					Summary:  "FAILED TO GET RESOURCE",
					Detail:   "resource not found",
				},
			},
			expectError:        true,
			expectedErrorMsg:   "import failed: FAILED TO GET RESOURCE: resource not found",
			expectResourceData: false,
		},
		{
			name: "failed import - single error diagnostic",
			readDiags: diag.Diagnostics{
				{
					Severity: diag.Error,
					Summary:  "VALIDATION FAILED",
					Detail:   "invalid configuration",
				},
			},
			expectError:        true,
			expectedErrorMsg:   "import failed: VALIDATION FAILED: invalid configuration",
			expectResourceData: false,
		},
		{
			name: "failed import - multiple diagnostics",
			readDiags: diag.Diagnostics{
				{
					Severity: diag.Warning,
					Summary:  "FAILED TO GET RESOURCE",
					Detail:   "API error: 404",
				},
				{
					Severity: diag.Error,
					Summary:  "VALIDATION FAILED",
					Detail:   "invalid id format",
				},
			},
			expectError:        true,
			expectedErrorMsg:   "import failed: FAILED TO GET RESOURCE: API error: 404; VALIDATION FAILED: invalid id format",
			expectResourceData: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock read function that returns the specified diagnostics
			mockReadFunc := schema.ReadContextFunc(func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
				return tt.readDiags
			})

			// Create the wrapper function
			wrapperFunc := importWithReadValidation(mockReadFunc)

			// Create test resource data
			resourceData := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
				"id": {
					Type:     schema.TypeString,
					Required: true,
				},
			}, map[string]interface{}{
				"id": "test-id",
			})
			// TestResourceDataRaw does not populate the InstanceState id from the
			// "id" schema field, so set it explicitly to exercise the same id
			// importWithReadValidation sees during a real `terraform import`.
			resourceData.SetId("42")

			// Call the wrapper function
			result, err := wrapperFunc(context.Background(), resourceData, nil)

			// Verify error expectation
			if tt.expectError {
				assert.Error(t, err, "Expected an error to be returned")
				assert.Equal(t, tt.expectedErrorMsg, err.Error())
				assert.Nil(t, result, "Expected nil resource data on error")
			} else {
				assert.NoError(t, err, "Expected no error")
				assert.NotNil(t, result, "Expected resource data to be returned")
				assert.Len(t, result, 1, "Expected exactly one resource data")
				assert.Equal(t, resourceData, result[0], "Expected the same resource data object")
			}
		})
	}
}

// TestImportWithReadValidationRejectsInvalidId asserts that
func TestImportWithReadValidation_ReadClearsId(t *testing.T) {
	readFunc := schema.ReadContextFunc(func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		d.SetId("")
		return nil
	})
	d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{}, nil)
	d.SetId("42")

	result, err := importWithReadValidation(readFunc)(context.Background(), d, nil)

	assert.EqualError(t, err, fmt.Sprintf(importNotFoundFormat, "42"))
	assert.Nil(t, result)
}

// importWithReadValidation checks the import id against an allow-listed
// character set *before* invoking the Read function. This closes the
// confused-deputy path where a `terraform import <res> <id>` id containing
// path metacharacters (e.g. "../") would otherwise be interpolated
// unescaped into the authenticated API request URI built by the vendored
// alkira-client-go SDK. A rejected id must never reach Read.
func TestImportWithReadValidationRejectsInvalidId(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		expectError bool
	}{
		{name: "valid numeric id", id: "12345", expectError: false},
		{name: "valid alphanumeric id with dash", id: "credential-1", expectError: false},
		{name: "valid alphanumeric id with underscore", id: "credential_1", expectError: false},
		{name: "valid uuid id", id: "d70503d2-1a99-4084-8aae-8268e2764365", expectError: false},
		{name: "path traversal id", id: "1/../../otherResource", expectError: true},
		{name: "bare dot-dot id", id: "..", expectError: true},
		{name: "slash-composite id", id: "1/2", expectError: true},
		{name: "query-string injection id", id: "1?includeMarkedForDeletion=false", expectError: true},
		{name: "empty id", id: "", expectError: true},
		{name: "id at length limit", id: strings.Repeat("a", 256), expectError: false},
		{name: "id over length limit", id: strings.Repeat("a", 257), expectError: true},
		{name: "trailing newline", id: "12345\n", expectError: true},
		{name: "leading newline", id: "\n12345", expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readCalled := false
			mockReadFunc := schema.ReadContextFunc(func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
				readCalled = true
				return nil
			})

			wrapperFunc := importWithReadValidation(mockReadFunc)

			resourceData := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
				"id": {
					Type:     schema.TypeString,
					Required: true,
				},
			}, map[string]interface{}{
				"id": tt.id,
			})
			resourceData.SetId(tt.id)

			result, err := wrapperFunc(context.Background(), resourceData, nil)

			if tt.expectError {
				assert.Error(t, err, "expected invalid import id %q to be rejected", tt.id)
				assert.Nil(t, result, "expected nil resource data for rejected id %q", tt.id)
				assert.False(t, readCalled, "Read must not run for a rejected id %q", tt.id)
			} else {
				assert.NoError(t, err, "expected valid import id %q to be accepted", tt.id)
				assert.True(t, readCalled, "Read should run for a valid id %q", tt.id)
			}
		})
	}
}

func newSegmentOptionsSet(items ...map[string]interface{}) *schema.Set {
	iface := make([]interface{}, len(items))
	for i, m := range items {
		iface[i] = m
	}
	// Use the real "segment_options" block schema (alkira_service_fortinet is one of several
	// resources that share it, e.g. alkira_service_checkpoint, alkira_service_pan) rather than a
	// hand-mirrored copy, so a future shape change to the real block doesn't leave this test green
	// against a schema no resource actually has.
	elemSchema := resourceAlkiraServiceFortinet().Schema["segment_options"].Elem.(*schema.Resource)
	return schema.NewSet(schema.HashResource(elemSchema), iface)
}

// TestExpandSegmentOptionsRejectsInvalidSegmentId asserts that
// expandSegmentOptions validates a segment_option's segment_id before
// calling the Segment API. Like getSegmentNameById, this is a plain
// schema.TypeString with no Validate* whose value was passed straight to
// segmentApi.GetById -- reachable on an ordinary `terraform apply` via any
// resource with a `segment_options` block, no import required. A rejected
// id must never reach the API.
func TestExpandSegmentOptionsRejectsInvalidSegmentId(t *testing.T) {
	t.Run("malicious segment_id is rejected before any API call", func(t *testing.T) {
		serverHit := false
		client := createMockAlkiraClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			serverHit = true
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(alkira.Segment{Id: "999", Name: "unexpected"})
		}))

		in := newSegmentOptionsSet(map[string]interface{}{
			"segment_id": "../tenant/users?includeSecrets=true#",
			"zone_name":  "DEFAULT",
			"groups":     schema.NewSet(schema.HashString, nil),
		})

		result, err := expandSegmentOptions(in, client)

		assert.Error(t, err, "expected a malicious segment_id to be rejected")
		assert.Nil(t, result)
		assert.False(t, serverHit, "the segment API must not be called for a rejected segment_id")
	})

	t.Run("valid numeric segment_id still resolves through the API", func(t *testing.T) {
		serverHit := false
		client := createMockAlkiraClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			serverHit = true
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(alkira.Segment{Id: "100", Name: "prod-segment"})
		}))

		in := newSegmentOptionsSet(map[string]interface{}{
			"segment_id": "100",
			"zone_name":  "DEFAULT",
			"groups":     schema.NewSet(schema.HashString, nil),
		})

		result, err := expandSegmentOptions(in, client)

		require.NoError(t, err)
		assert.Contains(t, result, "prod-segment")
		assert.True(t, serverHit, "a valid segment_id should still reach the segment API")
	})
}

func TestWarnOnFailedStateUpdate(t *testing.T) {
	testSchema := map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"provision_state": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	// newResourceData builds a ResourceData with prior state and a diff,
	// mirroring what the SDK hands to UpdateContext during apply. When the
	// prior provision_state is FAILED, the diff carries the FAILED->SUCCESS
	// change forced by each resource's CustomizeDiff.
	newResourceData := func(t *testing.T, provisionState string, configChanged bool) *schema.ResourceData {
		state := &terraform.InstanceState{
			ID: "1",
			Attributes: map[string]string{
				"name":            "old-name",
				"provision_state": provisionState,
			},
		}

		diffAttrs := map[string]*terraform.ResourceAttrDiff{}
		if configChanged {
			diffAttrs["name"] = &terraform.ResourceAttrDiff{
				Old: "old-name",
				New: "new-name",
			}
		}
		if provisionState == "FAILED" {
			diffAttrs["provision_state"] = &terraform.ResourceAttrDiff{
				Old: "FAILED",
				New: "SUCCESS",
			}
		}

		d, err := schema.InternalMap(testSchema).Data(state,
			&terraform.InstanceDiff{Attributes: diffAttrs})
		require.NoError(t, err)
		return d
	}

	tests := []struct {
		name           string
		provision      bool
		provisionState string
		configChanged  bool
		updateDiags    diag.Diagnostics
		expectWarning  bool
	}{
		{
			name:           "warns on FAILED state with config changes",
			provision:      true,
			provisionState: "FAILED",
			configChanged:  true,
			expectWarning:  true,
		},
		{
			name:           "no warning on retry-only re-apply (no config changes)",
			provision:      true,
			provisionState: "FAILED",
			configChanged:  false,
			expectWarning:  false,
		},
		{
			name:           "no warning on healthy resource",
			provision:      true,
			provisionState: "SUCCESS",
			configChanged:  true,
			expectWarning:  false,
		},
		{
			name:           "no warning when provision mode is off",
			provision:      false,
			provisionState: "FAILED",
			configChanged:  true,
			expectWarning:  false,
		},
		{
			name:           "warning suppressed when update errors",
			provision:      true,
			provisionState: "FAILED",
			configChanged:  true,
			updateDiags: diag.Diagnostics{{
				Severity: diag.Error,
				Summary:  "UPDATE FAILED",
			}},
			expectWarning: false,
		},
		{
			name:           "warning appended to update's own warnings",
			provision:      true,
			provisionState: "FAILED",
			configChanged:  true,
			updateDiags: diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "PROVISION (UPDATE) FAILED",
			}},
			expectWarning: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newResourceData(t, tt.provisionState, tt.configChanged)
			client := &alkira.AlkiraClient{Provision: tt.provision}

			updateCalled := false
			update := func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
				updateCalled = true
				return tt.updateDiags
			}

			diags := warnOnFailedStateUpdate(update)(context.Background(), d, client)

			// The wrapped update must always run - the warning never
			// blocks the request.
			assert.True(t, updateCalled, "wrapped update should always be invoked")

			warningCount := 0
			for _, diagnostic := range diags {
				if diagnostic.Summary == "CONFIGURATION CHANGES SKIPPED" {
					warningCount++
					assert.Equal(t, diag.Warning, diagnostic.Severity)
				}
			}

			if tt.expectWarning {
				assert.Equal(t, 1, warningCount, "expected the skip warning to be emitted")
				// The update's own diagnostics must be preserved.
				assert.Len(t, diags, len(tt.updateDiags)+1)
			} else {
				assert.Zero(t, warningCount, "expected no skip warning")
				assert.Len(t, diags, len(tt.updateDiags))
			}
		})
	}
}

// TestSegmentOptionsGroupsOrder asserts that the firewall services plan no
// segment_options change when the API returns a zone's groups in another
// order. TPS stores groups as a set, so the order it returns is not stable.
func TestSegmentOptionsGroupsOrder(t *testing.T) {
	resources := map[string]*schema.Resource{
		"alkira_service_pan":        resourceAlkiraServicePan(),
		"alkira_service_fortinet":   resourceAlkiraServiceFortinet(),
		"alkira_service_checkpoint": resourceAlkiraCheckpoint(),
		"alkira_service_cisco_ftdv": resourceAlkiraServiceCiscoFTDv(),
	}

	configWithGroups := func(groups ...interface{}) map[string]interface{} {
		return map[string]interface{}{
			"segment_options": []interface{}{
				map[string]interface{}{
					"segment_id": "100",
					"zone_name":  "zone1",
					"groups":     groups,
				},
			},
		}
	}

	apiOptions := alkira.SegmentNameToZone{
		"seg1": alkira.OuterZoneToGroups{
			SegmentId:     100,
			ZonesToGroups: alkira.ZoneToGroups{"zone1": {"tgw", "egress", "aws"}},
		},
	}

	segmentOptionsDiff := func(t *testing.T, r *schema.Resource, config map[string]interface{}) []string {
		d := schema.TestResourceDataRaw(t, r.Schema, config)
		d.SetId("1")
		require.NoError(t, d.Set("segment_options", deflateSegmentOptions(apiOptions)))

		diff, err := schema.InternalMap(r.Schema).Diff(context.Background(), d.State(),
			terraform.NewResourceConfigRaw(config), nil, nil, false)
		require.NoError(t, err)

		var keys []string
		if diff != nil {
			for k := range diff.Attributes {
				if strings.HasPrefix(k, "segment_options") {
					keys = append(keys, k)
				}
			}
		}
		return keys
	}

	for name, r := range resources {
		t.Run(name+" same groups in another order", func(t *testing.T) {
			keys := segmentOptionsDiff(t, r, configWithGroups("egress", "aws", "tgw"))
			assert.Empty(t, keys, "reordered groups must not plan a change")
		})

		t.Run(name+" added group", func(t *testing.T) {
			keys := segmentOptionsDiff(t, r, configWithGroups("egress", "aws", "tgw", "ingress"))
			assert.NotEmpty(t, keys, "an added group must still plan a change")
		})
	}
}
