package alkira

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/stretchr/testify/require"
)

func TestFortinetExpandGenerateFortinetInstances(t *testing.T) {

	expectedName := "testName"
	expectedSerialNumber := "serialNumber"
	expectedCredentialId := "credentialId"

	expectedFortinetInstance := alkira.FortinetInstance{
		Name:         expectedName,
		HostName:     expectedName,
		SerialNumber: expectedSerialNumber,
		CredentialId: expectedCredentialId,
	}

	m := makeMapFortinetInstance(expectedName, expectedSerialNumber, expectedCredentialId)
	m1 := makeMapFortinetInstance(expectedName+"1", expectedSerialNumber+"1", expectedCredentialId+"1")
	m2 := makeMapFortinetInstance(expectedName+"2", expectedSerialNumber+"2", expectedCredentialId+"2")
	mArr := []interface{}{m, m1, m2}

	client := &alkira.AlkiraClient{}
	actual, err := expandFortinetInstances("", "", mArr, client)
	require.NoError(t, err)
	require.Equal(t, len(actual), len(mArr))

	//Sets are unordered. We need to find our comparable item
	var mIndex int
	for i, v := range actual {
		if v.Name == expectedName {
			mIndex = i
			break
		}
	}

	require.Equal(t, expectedFortinetInstance, actual[mIndex])
}

func TestFortinetExpandFortinetZone(t *testing.T) {
	t.Skip("Test skipped: zone schema no longer exists in current resource definition")
	// expectedName := "ZONE_NAME"
	// expectedGroupName := "GROUP_NAME"

	// ifc := makeNumMapFortinetZone(9, expectedName, expectedGroupName)

	// names, groups := getNamesAndGroups(ifc)

	// s := schema.NewSet(schema.HashResource(zoneResourceFromFortinet()), ifc)

	// // expand fortinet zone
	// fz := expandFortinetZone(s)

	// // test for name and group inclusion
	// for k, v := range fz {
	// 	require.Contains(t, names, k)
	// 	require.Contains(t, groups, v)
	// }
}

func TestBuildFortinetInstanceCredential(t *testing.T) {
	keyFile := filepath.Join(t.TempDir(), "license.lic")
	require.NoError(t, os.WriteFile(keyFile, []byte("filekey"), 0o600))

	tests := []struct {
		name        string
		licenseType string
		scheme      string
		licenseKey  string
		keyPath     string
		flexToken   string
		want        *alkira.CredentialFortinetInstance
		wantErr     []string
	}{
		{
			name:        "point_based_with_flex_token",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "POINT_BASED",
			flexToken:   "tok",
			want:        &alkira.CredentialFortinetInstance{LicenseType: "BRING_YOUR_OWN", Scheme: "POINT_BASED", FlexToken: "tok"},
		},
		{
			name:        "point_based_with_key_and_token",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "POINT_BASED",
			licenseKey:  "key",
			flexToken:   "tok",
			want:        &alkira.CredentialFortinetInstance{LicenseType: "BRING_YOUR_OWN", LicenseKey: "key", Scheme: "POINT_BASED", FlexToken: "tok"},
		},
		{
			name:        "point_based_without_flex_token",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "POINT_BASED",
			licenseKey:  "key",
			wantErr:     []string{"flex_token"},
		},
		{
			name:        "term_based_with_key",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "TERM_BASED",
			licenseKey:  "key",
			want:        &alkira.CredentialFortinetInstance{LicenseType: "BRING_YOUR_OWN", LicenseKey: "key", Scheme: "TERM_BASED"},
		},
		{
			name:        "term_based_key_from_file",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "TERM_BASED",
			keyPath:     keyFile,
			want:        &alkira.CredentialFortinetInstance{LicenseType: "BRING_YOUR_OWN", LicenseKey: "filekey", Scheme: "TERM_BASED"},
		},
		{
			name:        "term_based_without_key",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "TERM_BASED",
			wantErr:     []string{"license_key"},
		},
		{
			name:        "term_based_with_flex_token",
			licenseType: "BRING_YOUR_OWN",
			scheme:      "TERM_BASED",
			licenseKey:  "key",
			flexToken:   "tok",
			wantErr:     []string{"flex_token", "POINT_BASED"},
		},
		{
			name:        "payg_returns_nil",
			licenseType: "PAY_AS_YOU_GO",
			scheme:      "TERM_BASED",
		},
		{
			name:        "payg_with_key_keeps_key_only",
			licenseType: "PAY_AS_YOU_GO",
			scheme:      "TERM_BASED",
			licenseKey:  "key",
			flexToken:   "tok",
			want:        &alkira.CredentialFortinetInstance{LicenseType: "PAY_AS_YOU_GO", LicenseKey: "key"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildFortinetInstanceCredential(tt.licenseType, tt.scheme, tt.licenseKey, tt.keyPath, tt.flexToken)

			if len(tt.wantErr) > 0 {
				require.Error(t, err)
				for _, s := range tt.wantErr {
					require.Contains(t, err.Error(), s)
				}
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFortinetExpandInstancesSendsFlexToken(t *testing.T) {
	var body map[string]interface{}
	var path string

	client := createMockAlkiraClient(t, func(w http.ResponseWriter, req *http.Request) {
		path = req.URL.Path
		require.NoError(t, json.NewDecoder(req.Body).Decode(&body))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(alkira.CredentialResponse{Id: "cred-1"})
	})

	in := []interface{}{
		map[string]interface{}{
			"name":          "i1",
			"serial_number": "sn",
			"flex_token":    "tok",
			"credential_id": "",
		},
	}

	got, err := expandFortinetInstances("BRING_YOUR_OWN", "POINT_BASED", in, client)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "cred-1", got[0].CredentialId)

	require.Equal(t, "/api/credentials/ftntfw-instance", path)
	cred, ok := body["credentials"].(map[string]interface{})
	require.True(t, ok, "request body should carry a credentials object")
	require.Equal(t, "POINT_BASED", cred["scheme"])
	require.Equal(t, "tok", cred["flexToken"])
	require.NotContains(t, cred, "licenseKey")
}

//
// TEST HELPERS
//

func makeMapFortinetInstance(name string, serialNumber string, credentialId string) map[string]interface{} {
	m := make(map[string]interface{})
	m["name"] = name
	m["serial_number"] = serialNumber
	m["credential_id"] = credentialId

	return m
}

// UNUSED: Commented out to suppress linter warnings
// func makeMapFortinetZone(name string, groups []interface{}) map[string]interface{} {
// 	m := make(map[string]interface{})
// 	m["name"] = name
// 	m["groups"] = groups
// 	return m
// }
//
// // makeNumMapFortinetZone could be adjusted for variability in the number of groups included
// // in each map. For now it is fixed at one.
// func makeNumMapFortinetZone(num int, baseName string, baseGroupsName string) []interface{} {
// 	var ifc []interface{}
//
// 	for i := 0; i < num; i++ {
// 		postfixedName := baseName + getStringFromResourceData(nil, "")
// 		if postfixedName == baseName {
// 			postfixedName = baseName
// 		}
// 		postFixedGroupsName := []interface{}{baseGroupsName}
// 		if len(postFixedGroupsName) > 0 {
// 			m := makeMapFortinetZone(postfixedName, postFixedGroupsName)
// 			ifc = append(ifc, m)
// 		}
// 	}
//
// 	return ifc
// }
//
// func getNamesAndGroups(i []interface{}) ([]string, [][]string) {
// 	var nameVals []string
// 	var groupVals [][]string
//
// 	for _, v := range i {
// 		name := v.(map[string]interface{})["name"]
// 		groups := v.(map[string]interface{})["groups"]
//
// 		nameVals = append(nameVals, name.(string))
//
// 		var s []string
// 		for _, p := range groups.([]interface{}) {
// 			s = append(s, p.(string))
// 		}
// 		groupVals = append(groupVals, s)
// 	}
//
// 	return nameVals, groupVals
// }
//
// // if tests break because of zoneResourceFromFortinet function it means the schema for our
// // fortinet resource has changed. In that instance we would need to adjust tests and make
// // sure that we haven't broken backward compatibility.
// func zoneResourceFromFortinet() *schema.Resource {
// 	r := resourceAlkiraServiceFortinet()
// 	return r.Schema["segment_options"].Elem.(*schema.Resource).Schema["zone"].Elem.(*schema.Resource)
// }
