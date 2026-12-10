package alkira

import (
	"fmt"
	"sort"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// validateLumenIntelligentGatewayOnRampRegions returns an error if any two instances share an
// on_ramp_region, so the duplicate surfaces at plan time instead of the API's 400. Same
// guard shape as Infoblox's validateInfobloxInstanceHostnames.
func validateLumenIntelligentGatewayOnRampRegions(instances []interface{}) error {
	seen := make(map[string]int, len(instances))
	for i, inst := range instances {
		cfg, ok := inst.(map[string]interface{})
		if !ok {
			continue
		}
		region, _ := cfg["on_ramp_region"].(string)
		if region == "" {
			continue
		}
		if prev, exists := seen[region]; exists {
			return fmt.Errorf(
				"instance[%d] and instance[%d] both use on_ramp_region %q; on_ramp_region must be unique across all instances",
				prev, i, region,
			)
		}
		seen[region] = i
	}
	return nil
}

func expandConnectorLumenIntelligentGatewaySegmentOptions(in []interface{}, m interface{}) ([]alkira.ConnectorLumenIntelligentGatewaySegmentOption, error) {
	options := make([]alkira.ConnectorLumenIntelligentGatewaySegmentOption, len(in))
	for i, v := range in {
		cfg := v.(map[string]interface{})
		segmentName, err := getSegmentNameById(cfg["segment_id"].(string), m)
		if err != nil {
			return nil, err
		}
		disableInternetExit := cfg["disable_internet_exit"].(bool)
		options[i] = alkira.ConnectorLumenIntelligentGatewaySegmentOption{
			SegmentName:           segmentName,
			AdvertiseOnPremRoutes: cfg["advertise_on_prem_routes"].(bool),
			DisableInternetExit:   &disableInternetExit,
		}
	}
	return options, nil
}

func flattenConnectorLumenIntelligentGatewaySegmentOptions(options []alkira.ConnectorLumenIntelligentGatewaySegmentOption, m interface{}) ([]map[string]interface{}, error) {
	result := make([]map[string]interface{}, len(options))
	for i, o := range options {
		segmentId, err := getSegmentIdByName(o.SegmentName, m)
		if err != nil {
			return nil, err
		}
		result[i] = map[string]interface{}{
			"segment_id":               segmentId,
			"advertise_on_prem_routes": o.AdvertiseOnPremRoutes,
			"disable_internet_exit":    o.DisableInternetExit == nil || *o.DisableInternetExit,
		}
	}
	return result, nil
}

// matchStoredInstances returns, for each block, the index of its stored instance or -1: an
// on_ramp_region pass for all blocks first, then a name pass over stored instances still unclaimed.
func matchStoredInstances(blocks []map[string]interface{}, stored []interface{}) []int {
	matched := make([]int, len(blocks))
	claimed := make([]bool, len(stored))
	for i, blk := range blocks {
		matched[i] = -1
		region, _ := blk["on_ramp_region"].(string)
		for j, v := range stored {
			sr, _ := v.(map[string]interface{})["on_ramp_region"].(string)
			if !claimed[j] && sr == region {
				matched[i], claimed[j] = j, true
				break
			}
		}
	}
	for i, blk := range blocks {
		if matched[i] >= 0 {
			continue
		}
		name, _ := blk["name"].(string)
		for j, v := range stored {
			sn, _ := v.(map[string]interface{})["name"].(string)
			if !claimed[j] && sn == name {
				matched[i], claimed[j] = j, true
				break
			}
		}
	}
	return matched
}

// expandConnectorLumenIntelligentGatewayInstances builds the request instances, carrying over the id
// of the stored instance each block matches, so a renamed block keeps its instance; an
// unmatched block gets no id and is created as new.
func expandConnectorLumenIntelligentGatewayInstances(in []interface{}, stored []interface{}) []alkira.ConnectorLumenIntelligentGatewayInstance {
	blocks := make([]map[string]interface{}, len(in))
	for i, v := range in {
		blocks[i] = v.(map[string]interface{})
	}
	matched := matchStoredInstances(blocks, stored)
	instances := make([]alkira.ConnectorLumenIntelligentGatewayInstance, len(in))
	for i, cfg := range blocks {
		onRampRegion, _ := cfg["on_ramp_region"].(string)
		id := 0
		if matched[i] >= 0 {
			id, _ = stored[matched[i]].(map[string]interface{})["id"].(int)
		}
		instances[i] = alkira.ConnectorLumenIntelligentGatewayInstance{Name: cfg["name"].(string), Id: id, OnRampRegion: onRampRegion}
	}
	return instances
}

func flattenConnectorLumenIntelligentGatewayInstances(instances []alkira.ConnectorLumenIntelligentGatewayInstance) []map[string]interface{} {
	result := make([]map[string]interface{}, len(instances))
	for i, in := range instances {
		result[i] = map[string]interface{}{
			"id":                in.Id,
			"name":              in.Name,
			"on_ramp_region":    in.OnRampRegion,
			"bandwidth_in_mbps": in.BandwidthInMbps,
		}
	}
	return result
}

// orderInstancesByPriorState reorders flattened instances to the position of the prior-state
// instance each matches (on_ramp_region, then name), appending unmatched ones in API order, so
// a rename or an API re-ordering doesn't show as a permanent diff.
func orderInstancesByPriorState(flattened []map[string]interface{}, priorOrder []interface{}) []map[string]interface{} {
	matched := matchStoredInstances(flattened, priorOrder)
	idx := make([]int, len(flattened))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool {
		pi, pj := matched[idx[i]], matched[idx[j]]
		if pi >= 0 && pj >= 0 {
			return pi < pj
		}
		return pi >= 0 && pj < 0
	})
	result := make([]map[string]interface{}, len(flattened))
	for i, k := range idx {
		result[i] = flattened[k]
	}
	return result
}

func generateConnectorLumenIntelligentGatewayRequest(d *schema.ResourceData, m interface{}) (*alkira.ConnectorLumenIntelligentGateway, error) {
	segmentOptions, err := expandConnectorLumenIntelligentGatewaySegmentOptions(d.Get("segment_options").([]interface{}), m)
	if err != nil {
		return nil, err
	}
	old, new := d.GetChange("instance")

	return &alkira.ConnectorLumenIntelligentGateway{
		Name:                      d.Get("name").(string),
		Description:               d.Get("description").(string),
		Cxp:                       d.Get("cxp").(string),
		Group:                     d.Get("group").(string),
		Size:                      d.Get("size").(string),
		Enabled:                   d.Get("enabled").(bool),
		BillingTags:               convertTypeSetToIntList(d.Get("billing_tag_ids").(*schema.Set)),
		LumenIntelligentGatewayId: d.Get("lumen_intelligent_gateway_id").(int),
		LoopbackPrefix:            d.Get("loopback_prefix").(string),
		SegmentOptions:            segmentOptions,
		Instances:                 expandConnectorLumenIntelligentGatewayInstances(new.([]interface{}), old.([]interface{})),
	}, nil
}

func setConnectorLumenIntelligentGateway(d *schema.ResourceData, connector *alkira.ConnectorLumenIntelligentGateway, m interface{}) diag.Diagnostics {
	segmentOptions, err := flattenConnectorLumenIntelligentGatewaySegmentOptions(connector.SegmentOptions, m)
	if err != nil {
		return diag.FromErr(err)
	}
	d.Set("name", connector.Name)
	d.Set("description", connector.Description)
	d.Set("cxp", connector.Cxp)
	d.Set("group", connector.Group)
	d.Set("size", connector.Size)
	d.Set("enabled", connector.Enabled)
	d.Set("billing_tag_ids", connector.BillingTags)
	d.Set("lumen_intelligent_gateway_id", connector.LumenIntelligentGatewayId)
	d.Set("loopback_prefix", connector.LoopbackPrefix)
	d.Set("implicit_group_id", connector.ImplicitGroupId)
	if err := d.Set("segment_options", segmentOptions); err != nil {
		return diag.FromErr(err)
	}
	ordered := orderInstancesByPriorState(flattenConnectorLumenIntelligentGatewayInstances(connector.Instances), d.Get("instance").([]interface{}))
	if err := d.Set("instance", ordered); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
