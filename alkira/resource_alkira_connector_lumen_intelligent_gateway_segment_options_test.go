package alkira

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// disable_internet_exit defaults to true, and an explicit false must reach the API as false.
func TestExpandLumenIntelligentGatewaySegmentOptionsDisableInternetExit(t *testing.T) {
	r := Provider().ResourcesMap["alkira_connector_lumen_intelligent_gateway"]
	c := mcgwConnectorClient(t, func(req *http.Request) (int, string) {
		if req.Method == "GET" && req.URL.Path == "/tenantnetworks/1/segments/1" {
			return 200, `{"id":1,"name":"segment1"}`
		}
		t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
		return 500, ""
	})

	tests := []struct {
		name    string
		options map[string]interface{}
		want    bool
	}{
		{name: "omitted defaults to true", options: map[string]interface{}{"segment_id": "1"}, want: true},
		{name: "explicit false is sent", options: map[string]interface{}{"segment_id": "1", "disable_internet_exit": false}, want: false},
		{name: "explicit true is sent", options: map[string]interface{}{"segment_id": "1", "disable_internet_exit": true}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"segment_options": []interface{}{tt.options},
			})

			got, err := expandConnectorLumenIntelligentGatewaySegmentOptions(d.Get("segment_options").([]interface{}), c)
			if err != nil {
				t.Fatal(err)
			}
			if got[0].DisableInternetExit == nil {
				t.Fatal("DisableInternetExit is nil, want it always sent")
			}
			if *got[0].DisableInternetExit != tt.want {
				t.Errorf("DisableInternetExit = %v, want %v", *got[0].DisableInternetExit, tt.want)
			}
		})
	}
}
