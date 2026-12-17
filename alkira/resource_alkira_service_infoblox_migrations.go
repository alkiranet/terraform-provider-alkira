package alkira

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// resourceInfobloxV0 is the schema before the anycast `ips` and `backup_cxps`
// fields changed from TypeList to TypeSet. The state upgrader uses it to decode
// V0 state. Only types and nesting matter here, so descriptions, validators and
// diff functions are omitted.
func resourceInfobloxV0() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"anycast": {
				Type:     schema.TypeSet,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"ips": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"backup_cxps": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"billing_tag_ids": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"cxp": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"global_cidr_list_id": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"provision_state": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"grid_master": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"external": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"username": {
							Type:     schema.TypeString,
							Required: true,
						},
						"password": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
						"credential_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"instance": {
				Type:     schema.TypeList,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"anycast_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"id": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"credential_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"hostname": {
							Type:     schema.TypeString,
							Required: true,
						},
						"model": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"password": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"platform": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"join_token": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"type": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"version": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"license_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"segment_ids": {
				Type:     schema.TypeSet,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"size": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"service_group_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"service_group_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"service_group_implicit_group_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"shared_secret": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"shared_secret_credential_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"allow_list_id": {
				Type:     schema.TypeInt,
				Optional: true,
			},
		},
	}
}

// resourceInfobloxStateUpgradeV0 migrates V0 state to V1. The anycast values are
// plain strings, so the raw state passes through unchanged and the SDK re-keys
// the list entries under the TypeSet schema.
func resourceInfobloxStateUpgradeV0(_ context.Context, rawState map[string]interface{}, _ interface{}) (map[string]interface{}, error) {
	log.Printf("[INFO] ServiceInfoblox state migration from V0 to V1 (anycast ips/backup_cxps: TypeList -> TypeSet)")
	return rawState, nil
}
