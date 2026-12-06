package alkira

import (
	"reflect"
	"testing"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func toInterfaceSlice(in []map[string]interface{}) []interface{} {
	out := make([]interface{}, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}

// TestExpandFlattenInstances: a round-trip through flatten (API -> state) and back through
// instanceIdsByOnRampRegion/expand (state -> request) keeps each instance's id by on_ramp_region, carries
// on_ramp_region through (it is sent on every request, not read-only), and the computed
// bandwidth_in_mbps survives being stored in state.
func TestExpandFlattenInstances(t *testing.T) {
	r := resourceAlkiraConnectorLumenIntelligentGateway()
	instances := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Id: 1, Name: "a", OnRampRegion: "us-east-1 - US East (N. Virginia) - Reston", BandwidthInMbps: 1000},
		{Id: 2, Name: "b", OnRampRegion: "us-east-1 - US East (N. Virginia) - Ashburn 100G", BandwidthInMbps: 2000},
	}
	flattened := flattenConnectorLumenIntelligentGatewayInstances(instances)

	d := schema.TestResourceDataRaw(t, r.Schema, nil)
	if err := d.Set("instance", flattened); err != nil {
		t.Fatal(err)
	}
	stored := d.Get("instance").([]interface{})

	for i, want := range instances {
		got := stored[i].(map[string]interface{})
		if got["bandwidth_in_mbps"] != want.BandwidthInMbps || got["on_ramp_region"] != want.OnRampRegion {
			t.Fatalf("fields lost in state round-trip: %#v", got)
		}
	}

	out := expandConnectorLumenIntelligentGatewayInstances(stored, stored)
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Name: "a", Id: 1, OnRampRegion: "us-east-1 - US East (N. Virginia) - Reston"},
		{Name: "b", Id: 2, OnRampRegion: "us-east-1 - US East (N. Virginia) - Ashburn 100G"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func instanceBlocks(pairs ...[2]string) []interface{} {
	out := make([]map[string]interface{}, len(pairs))
	for i, p := range pairs {
		out[i] = map[string]interface{}{"name": p[0], "on_ramp_region": p[1]}
	}
	return toInterfaceSlice(out)
}

func storedInstances() []interface{} {
	return toInterfaceSlice([]map[string]interface{}{
		{"name": "a", "id": 1, "on_ramp_region": "r1"},
		{"name": "b", "id": 2, "on_ramp_region": "r2"},
		{"name": "c", "id": 3, "on_ramp_region": "r3"},
	})
}

func TestRenamedInstanceKeepsId(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"a2", "r1"}, [2]string{"b", "r2"}, [2]string{"c", "r3"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Name: "a2", Id: 1, OnRampRegion: "r1"}, {Name: "b", Id: 2, OnRampRegion: "r2"}, {Name: "c", Id: 3, OnRampRegion: "r3"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func TestNewOnRampGetsNoId(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"a", "r1"}, [2]string{"d", "r4"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{{Name: "a", Id: 1, OnRampRegion: "r1"}, {Name: "d", Id: 0, OnRampRegion: "r4"}}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func TestDeleteAndAddOnSameOnRampKeepsId(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"b", "r2"}, [2]string{"c", "r3"}, [2]string{"x", "r1"}), storedInstances())
	if out[2].Id != 1 {
		t.Fatalf("got id %d, want the existing instance's id 1 for the same on-ramp", out[2].Id)
	}
}

func TestOrderInstancesByPriorState(t *testing.T) {
	prior := instanceBlocks([2]string{"a", "r1"}, [2]string{"b", "r2"})

	t.Run("api_reorders_known_instances", func(t *testing.T) {
		apiOrder := []map[string]interface{}{{"name": "b", "on_ramp_region": "r2"}, {"name": "a", "on_ramp_region": "r1"}}
		got := orderInstancesByPriorState(apiOrder, prior)
		if got[0]["on_ramp_region"] != "r1" || got[1]["on_ramp_region"] != "r2" {
			t.Fatalf("got %#v, want state order [r1, r2]", got)
		}
	})

	t.Run("new_api_only_instance_appended", func(t *testing.T) {
		apiOrder := []map[string]interface{}{{"name": "b", "on_ramp_region": "r2"}, {"name": "c", "on_ramp_region": "r3"}, {"name": "a", "on_ramp_region": "r1"}}
		got := orderInstancesByPriorState(apiOrder, prior)
		want := []string{"r1", "r2", "r3"}
		for i, w := range want {
			if got[i]["on_ramp_region"] != w {
				t.Fatalf("got %#v, want order %v", got, want)
			}
		}
	})

	t.Run("on_ramp_change_same_name_keeps_order", func(t *testing.T) {
		apiOrder := []map[string]interface{}{{"name": "b", "on_ramp_region": "r2"}, {"name": "a", "on_ramp_region": "r9"}}
		got := orderInstancesByPriorState(apiOrder, prior)
		if got[0]["name"] != "a" || got[1]["name"] != "b" {
			t.Fatalf("got %#v, want instance a kept first", got)
		}
	})

	t.Run("rename_keeps_order", func(t *testing.T) {
		apiOrder := []map[string]interface{}{{"name": "b", "on_ramp_region": "r2"}, {"name": "a2", "on_ramp_region": "r1"}}
		got := orderInstancesByPriorState(apiOrder, prior)
		if got[0]["name"] != "a2" || got[1]["name"] != "b" {
			t.Fatalf("got %#v, want renamed instance kept first", got)
		}
	})
}

func TestChangedOnRampSameNameKeepsId(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"a", "r9"}, [2]string{"b", "r2"}, [2]string{"c", "r3"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Name: "a", Id: 1, OnRampRegion: "r9"}, {Name: "b", Id: 2, OnRampRegion: "r2"}, {Name: "c", Id: 3, OnRampRegion: "r3"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func TestChangedNameAndOnRampGetsNoId(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"a2", "r9"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{{Name: "a2", Id: 0, OnRampRegion: "r9"}}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func TestNameFallbackCannotStealClaimedInstance(t *testing.T) {
	// stored a is on r1; block "x" claims it by on-ramp, so block "a" on a new on-ramp must not also get id 1.
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"a", "r9"}, [2]string{"x", "r1"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Name: "a", Id: 0, OnRampRegion: "r9"}, {Name: "x", Id: 1, OnRampRegion: "r1"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

func TestReorderedBlocksKeepIdWithOnRamp(t *testing.T) {
	out := expandConnectorLumenIntelligentGatewayInstances(instanceBlocks([2]string{"c", "r3"}, [2]string{"a", "r1"}, [2]string{"b", "r2"}), storedInstances())
	want := []alkira.ConnectorLumenIntelligentGatewayInstance{
		{Name: "c", Id: 3, OnRampRegion: "r3"}, {Name: "a", Id: 1, OnRampRegion: "r1"}, {Name: "b", Id: 2, OnRampRegion: "r2"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %#v, want %#v", out, want)
	}
}

// TestValidateLumenIntelligentGatewayOnRampRegions: two instances sharing an on_ramp_region fail
// plan-time validation naming the duplicate; unique regions pass.
func TestValidateLumenIntelligentGatewayOnRampRegions(t *testing.T) {
	t.Run("duplicate_rejected", func(t *testing.T) {
		instances := toInterfaceSlice([]map[string]interface{}{
			{"name": "a", "on_ramp_region": "us-east-1 - US East (N. Virginia) - Reston"},
			{"name": "b", "on_ramp_region": "us-east-1 - US East (N. Virginia) - Reston"},
		})
		err := validateLumenIntelligentGatewayOnRampRegions(instances)
		if err == nil {
			t.Fatal("want an error for a duplicate on_ramp_region, got nil")
		}
	})

	t.Run("unique_accepted", func(t *testing.T) {
		instances := toInterfaceSlice([]map[string]interface{}{
			{"name": "a", "on_ramp_region": "us-east-1 - US East (N. Virginia) - Reston"},
			{"name": "b", "on_ramp_region": "us-east-1 - US East (N. Virginia) - Ashburn 100G"},
		})
		if err := validateLumenIntelligentGatewayOnRampRegions(instances); err != nil {
			t.Fatalf("want no error for unique on_ramp_region values, got %v", err)
		}
	})
}

// TestDuplicateInstanceNamesRejected: two instance blocks sharing a name fail plan-time
// validation naming the duplicate; unique names pass.
