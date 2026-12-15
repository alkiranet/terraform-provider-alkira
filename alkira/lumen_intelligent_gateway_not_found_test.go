package alkira

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const notFoundBody = `{"code":"AK000003","message":"Could not find connector with id : 42"}`

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"client-get 404", fmt.Errorf("client-get(client-abc): 404 %s", notFoundBody), true},
		{"client-get 500", errors.New("client-get(client-abc): 500 internal error"), false},
		{"500 whose body mentions 404", errors.New(`client-get(client-abc): 500 {"message":"upstream returned 404 for x"}`), false},
		{"404 with an empty body", errors.New("client-get(client-abc): 404 "), true},
		{"400 whose body contains a 404 status", errors.New(`client-get(client-abc): 400 {"message":"lumen (GET /x): 404 Not Found"}`), false},
		{"404 without client-get prefix", errors.New("some other error): 404 x"), false},
		{"nil", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNotFound(tc.err); got != tc.want {
				t.Errorf("isNotFound = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLumenIntelligentGatewayReadNotFound(t *testing.T) {
	resources := []struct {
		name     string
		resource string
	}{
		{"gateway", "alkira_lumen_intelligent_gateway"},
		{"connector", "alkira_connector_lumen_intelligent_gateway"},
	}
	cases := []struct {
		name       string
		status     int
		body       string
		markNew    bool
		wantID     string
		wantWarned bool
	}{
		{"404 clears the id", http.StatusNotFound, notFoundBody, false, "", false},
		{"403 keeps the id and warns", http.StatusForbidden, `{"message":"forbidden"}`, false, "42", true},
		{"404 on a new resource keeps the id and warns", http.StatusNotFound, notFoundBody, true, "42", true},
	}
	for _, res := range resources {
		for _, tc := range cases {
			t.Run(res.name+"/"+tc.name, func(t *testing.T) {
				r := Provider().ResourcesMap[res.resource]
				if r == nil {
					t.Fatalf("%s is not registered", res.resource)
				}
				d := schema.TestResourceDataRaw(t, r.Schema, nil)
				d.SetId("42")
				if tc.markNew {
					d.MarkNewResource()
				}
				c := createMockAlkiraClient(t, func(w http.ResponseWriter, req *http.Request) {
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				})
				c.Client.RetryMax = 0

				diags := r.ReadContext(context.Background(), d, c)

				if d.Id() != tc.wantID {
					t.Errorf("id = %q, want %q", d.Id(), tc.wantID)
				}
				if tc.wantWarned {
					if len(diags) != 1 || !strings.Contains(diags[0].Summary, "FAILED TO GET RESOURCE") {
						t.Errorf("want the FAILED TO GET RESOURCE warning, got %v", diags)
					}
				} else if len(diags) != 0 {
					t.Errorf("want no diagnostics, got %v", diags)
				}
			})
		}
	}
}

func TestConnectorLumenIntelligentGatewayImportNotFound(t *testing.T) {
	r := Provider().ResourcesMap["alkira_connector_lumen_intelligent_gateway"]
	d := schema.TestResourceDataRaw(t, r.Schema, nil)
	d.SetId("42")
	c := createMockAlkiraClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(notFoundBody))
	})
	c.Client.RetryMax = 0

	_, err := r.Importer.StateContext(context.Background(), d, c)
	if err == nil || err.Error() != fmt.Sprintf(importNotFoundFormat, "42") {
		t.Fatalf("err = %v, want %q", err, fmt.Sprintf(importNotFoundFormat, "42"))
	}
}
