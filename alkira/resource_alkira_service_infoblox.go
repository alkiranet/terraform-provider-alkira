package alkira

import (
	"context"
	"fmt"

	"github.com/alkiranet/alkira-client-go/alkira"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlkiraInfoblox() *schema.Resource {
	return &schema.Resource{
		Description:   "Provide Infoblox service resource (**BETA**).",
		CreateContext: resourceInfoblox,
		ReadContext:   resourceInfobloxRead,
		UpdateContext: warnOnFailedStateUpdate(resourceInfobloxUpdate),
		DeleteContext: resourceInfobloxDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			client := m.(*alkira.AlkiraClient)

			old, _ := d.GetChange("provision_state")

			if client.Provision && old == "FAILED" {
				d.SetNew("provision_state", "SUCCESS")
			}

			// Hostnames are the keys used to match instances across list reorders
			// (id/credential_id remap in expandInfobloxInstances) — duplicates make
			// that lookup unreliable, so reject them at plan time.
			if err := validateInfobloxInstanceHostnames(d.Get("instance").([]interface{})); err != nil {
				return err
			}

			// The server rejects a platform change after provisioning (both directions);
			// surface it at plan time instead of a confusing apply-time 400. Matched by
			// hostname, not list position. (CustomizeDiff, not ForceNew — ForceNew on an
			// instance attribute would replace the whole service.)
			if d.Id() != "" && d.HasChange("instance") {
				oldRaw, newRaw := d.GetChange("instance")
				oldPlatform := make(map[string]string)
				for _, o := range oldRaw.([]interface{}) {
					cfg, ok := o.(map[string]interface{})
					if !ok {
						continue
					}
					hostname, _ := cfg["hostname"].(string)
					platform, _ := cfg["platform"].(string)
					if platform == "" {
						platform = "NIOS"
					}
					if hostname != "" {
						oldPlatform[hostname] = platform
					}
				}
				for _, n := range newRaw.([]interface{}) {
					cfg, ok := n.(map[string]interface{})
					if !ok {
						continue
					}
					hostname, _ := cfg["hostname"].(string)
					platform, _ := cfg["platform"].(string)
					if platform == "" {
						platform = "NIOS"
					}
					if prev, exists := oldPlatform[hostname]; exists && prev != platform {
						return fmt.Errorf("instance %q: 'platform' cannot be changed after the service is provisioned (was %q, now %q)",
							hostname, prev, platform)
					}
				}
			}

			// A changed shared_secret gets a new credential on apply. After an
			// import the old value is empty and its diff is suppressed, so the
			// credential is kept; HasChange here does not see that suppression.
			if oldSecret, newSecret := d.GetChange("shared_secret"); d.Id() != "" &&
				oldSecret != "" && oldSecret != newSecret {
				if err := d.SetNewComputed("shared_secret_credential_id"); err != nil {
					return err
				}
			}

			return nil
		},
		Importer: &schema.ResourceImporter{
			StateContext: importWithReadValidation(resourceInfobloxRead),
		},
		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 0,
				Type:    resourceInfobloxV0().CoreConfigSchema().ImpliedType(),
				Upgrade: resourceInfobloxStateUpgradeV0,
			},
		},
		Schema: map[string]*schema.Schema{
			"anycast": {
				Type:        schema.TypeSet,
				Required:    true,
				Description: "Defines the AnyCast policy.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Description: "Defines if AnyCast should be enabled. Default value is `false`.",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
						},
						"ips": {
							Description: "The IPs to be used when AnyCast is enabled. When AnyCast " +
								"is enabled this set cannot be empty. The IPs used for AnyCast MUST " +
								"NOT overlap the CIDR of `alkira_segment` resource associated with " +
								"the service.",
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"backup_cxps": {
							Description: "The `backup_cxps` to be used when the current " +
								"Infoblox service is not available. It also needs to " +
								"have a configured Infoblox service in order to take advantage of " +
								"this feature. It is NOT required that the `backup_cxps` should have " +
								"a configured Infoblox service before it can be designated as a backup.",
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"billing_tag_ids": {
				Description: "Billing tags to be associated with " +
					"the resource. (see resource `alkira_billing_tag`).",
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"cxp": {
				Description: "The CXP where the service should be provisioned.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"description": {
				Description: "The description of the Infoblox service.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"global_cidr_list_id": {
				Description: "The ID of the global cidr list to be " +
					"associated with the Infoblox service.",
				Type:     schema.TypeInt,
				Required: true,
			},
			"provision_state": {
				Description: "The provision state of the resource.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"grid_master": {
				Type:     schema.TypeList,
				Optional: true,
				Description: "Defines the properties of the Infoblox grid " +
					"master. Required for `NIOS` instances; **omit for a " +
					"`NIOS_X`-only service** (the server rejects gridMaster " +
					"for NIOS-X-only).",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"external": {
							Description: "Whether the grid master is external (not " +
								"provisioned by Alkira). Derived by the server: `true` when " +
								"`ip` is set, `false` otherwise. Any configured value is " +
								"ignored.",
							Type:       schema.TypeBool,
							Optional:   true,
							Computed:   true,
							Deprecated: "Derived by the server from `ip`; the configured value is ignored. Remove it from the configuration.",
						},
						"ip": {
							Description: "The IP address of the grid master.",
							Type:        schema.TypeString,
							Computed:    true,
							Optional:    true,
						},
						"name": {
							Description: "Name of the grid master.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"username": {
							Description: "The Grid Master user name.",
							Type:        schema.TypeString,
							Required:    true,
							DiffSuppressFunc: suppressCredentialSecretDiff(
								"credential_id", true),
						},
						"password": {
							Description: "The Grid Master password.",
							Type:        schema.TypeString,
							Sensitive:   true,
							Required:    true,
							DiffSuppressFunc: suppressCredentialSecretDiff(
								"credential_id", true),
						},
						"credential_id": {
							Description: "The credential ID of the Grid Master.",
							Type:        schema.TypeString,
							Computed:    true,
						},
					},
				},
			},
			"instance": {
				Type:     schema.TypeList,
				Required: true,
				Description: "The properties pertaining to each individual " +
					"instance of the Infoblox service. When adding instances to " +
					"an existing service, **append them at the end of the list** — " +
					"inserting before existing entries shifts list indexes and " +
					"makes the plan re-map existing instances.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"anycast_enabled": {
							Description: " This knob controls whether AnyCast is to be enabled " +
								"for this instance or not. AnyCast can only be enabled on an " +
								"instance if it is also enabled on the service. The default value is `false`.",
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"id": {
							Description: "The ID of the Infoblox instance.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"credential_id": {
							Description: "The credential ID of the Infoblox instance.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"hostname": {
							Description: "The host name of the instance. The " +
								"host name MUST always have a suffix `.localdomain`.",
							Type:     schema.TypeString,
							Required: true,
						},
						"model": {
							Description: "The model of the Infoblox instance. " +
								"Not used for `NIOS_X` platform instances.",
							Type:     schema.TypeString,
							Optional: true,
						},
						"password": {
							Description: "The password associated with the " +
								"infoblox instance. Not used for `NIOS_X` " +
								"platform instances.",
							Type:             schema.TypeString,
							Sensitive:        true,
							Optional:         true,
							DiffSuppressFunc: suppressInfobloxInstanceSecretDiff,
						},
						"platform": {
							Description: "The platform type of the Infoblox " +
								"instance. The value could be `NIOS` or " +
								"`NIOS_X`. When not specified, it defaults to " +
								"`NIOS`. Immutable once the service is provisioned " +
								"(enforced at plan time).",
							Type:     schema.TypeString,
							Optional: true,
							// Computed: the backend defaults this to NIOS when the
							// config omits it and returns that value on Read. Without
							// Computed the plan compares an empty config against a
							// "NIOS" state on every run and never converges.
							Computed: true,
							ValidateFunc: validation.StringInSlice([]string{
								"NIOS", "NIOS_X"}, false),
						},
						"join_token": {
							Description: "The join token used to register a " +
								"`NIOS_X` platform instance. Only used for " +
								"`NIOS_X` platform instances. The token is " +
								"injected at instance launch; changing it after " +
								"the instance is provisioned has no effect on " +
								"the running instance.",
							Type:             schema.TypeString,
							Optional:         true,
							DiffSuppressFunc: suppressInfobloxInstanceSecretDiff,
							Sensitive:        true,
						},
						"type": {
							Description: "The type of the Infoblox instance that " +
								"is to be provisioned. The value could be `MASTER`, " +
								"`MASTER_CANDIDATE` and `MEMBER`.",
							Type:     schema.TypeString,
							Optional: true,
							ValidateFunc: validation.StringInSlice([]string{
								"MASTER", "MASTER_CANDIDATE", "MEMBER"}, false),
						},
						"version": {
							Description: "The version of the Infoblox to be " +
								"used. Please check Alkira Portal for all " +
								"supported versions",
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"license_type": {
				Description: "Infoblox license type, only " +
					"`BRING_YOUR_OWN` is supported right now.",
				Type:     schema.TypeString,
				Required: true,
				ValidateFunc: validation.StringInSlice([]string{
					"BRING_YOUR_OWN"}, false),
			},
			"name": {
				Description: "Name of the Infoblox service.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"segment_ids": {
				Description: "IDs of segments associated with the service.",
				Type:        schema.TypeSet,
				Required:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"size": {
				Description: "The size of the service, one of `SMALL`, " +
					"`MEDIUM`, `LARGE` or `2LARGE`. Used for `NIOS_X` image sizing " +
					"(`NIOS` instances derive size from the model and ignore it). " +
					"When not specified, it defaults to `SMALL`.",
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"SMALL", "MEDIUM", "LARGE", "2LARGE"}, false),
			},
			"service_group_name": {
				Description: "The name of the service group to be associated " +
					"with the service. A service group represents the " +
					"service in traffic policies, route policies " +
					"and when configuring segment resource shares.",
				Type:     schema.TypeString,
				Required: true,
			},
			"service_group_id": {
				Description: "The ID of the service group to be associated " +
					"with the service. A service group represents the " +
					"service in traffic policies, route policies " +
					"and when configuring segment resource shares.",
				Type:     schema.TypeInt,
				Computed: true,
			},
			"service_group_implicit_group_id": {
				Description: "The ID of the implicit group to be associated " +
					"with the service.",
				Type:     schema.TypeInt,
				Computed: true,
			},
			"shared_secret": {
				Description: "Shared Secret of the InfoBlox grid. Required for " +
					"`NIOS`; **omit for a `NIOS_X`-only service** (the server " +
					"rejects shared secret for NIOS-X-only).",
				Type:         schema.TypeString,
				Sensitive:    true,
				Optional:     true,
				ValidateFunc: validation.StringIsNotEmpty,
				DiffSuppressFunc: suppressCredentialSecretDiff(
					"shared_secret_credential_id", true),
			},
			"shared_secret_credential_id": {
				Description: "The credential ID of the shared secret.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"allow_list_id": {
				Description: "The ID of the `alkira_policy_prefix_list` to be used to whitelist prefixes for the service.",
				Type:        schema.TypeInt,
				Optional:    true,
			},
		},
	}
}

func resourceInfoblox(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceInfoblox(m.(*alkira.AlkiraClient))

	// Construct request
	request, err := generateInfobloxRequest(d, m)

	if err != nil {
		return diag.FromErr(err)
	}

	// Send create request
	response, provState, err, valErr, provErr := api.Create(request)

	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(string(response.Id))

	// Handle validation errors
	if client.Validate && valErr != nil {
		var diags diag.Diagnostics
		// Try to read the resource to preserve any successfully created state
		readDiags := resourceInfobloxRead(ctx, d, m)
		if readDiags.HasError() {
			diags = append(diags, readDiags...)
		}

		// Add the validation error
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "VALIDATION (CREATE) FAILED",
			Detail:   fmt.Sprintf("%s", valErr),
		})

		return diags
	}

	// Set provision state
	if client.Provision {
		d.Set("provision_state", provState)

		if provState == "FAILED" {
			return diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "PROVISION (CREATE) FAILED",
				Detail:   fmt.Sprintf("%s", provErr),
			}}
		}
	}

	return resourceInfobloxRead(ctx, d, m)
}

func resourceInfobloxRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceInfoblox(m.(*alkira.AlkiraClient))

	infoblox, provState, err := api.GetById(d.Id())

	if err != nil {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "FAILED TO GET RESOURCE",
			Detail:   fmt.Sprintf("%s", err),
		}}
	}

	setAllInfobloxResourceFields(d, infoblox)

	// Convert segment names from API to segment IDs for state
	segmentIds, err := convertSegmentNamesToSegmentIds(infoblox.Segments, m)
	if err != nil {
		return diag.FromErr(err)
	}
	d.Set("segment_ids", segmentIds)

	// Set provision state
	if client.Provision && provState != "" {
		d.Set("provision_state", provState)
	}

	return nil
}

func resourceInfobloxUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	// INIT
	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceInfoblox(m.(*alkira.AlkiraClient))

	// Construct request
	request, err := generateInfobloxRequest(d, m)

	if err != nil {
		return diag.FromErr(err)
	}

	// Send update request
	provState, err, valErr, provErr := api.Update(d.Id(), request)

	if err != nil {
		return diag.FromErr(err)
	}

	// Handle validation errors
	if client.Validate && valErr != nil {
		var diags diag.Diagnostics
		// Try to read the resource to preserve current state
		readDiags := resourceInfobloxRead(ctx, d, m)
		if readDiags.HasError() {
			diags = append(diags, readDiags...)
		}

		// Add the validation error
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "VALIDATION (UPDATE) FAILED",
			Detail:   fmt.Sprintf("%s", valErr),
		})

		return diags
	}

	// Set provision state
	if client.Provision {
		d.Set("provision_state", provState)

		if provState == "FAILED" {
			return diag.Diagnostics{{
				Severity: diag.Warning,
				Summary:  "PROVISION (UPDATE) FAILED",
				Detail:   fmt.Sprintf("%s", provErr),
			}}
		}
	}

	return resourceInfobloxRead(ctx, d, m)
}

func resourceInfobloxDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceInfoblox(m.(*alkira.AlkiraClient))

	_, err, valErr, provErr := api.Delete(d.Id())

	if err != nil {
		// Terraform may not print "with <resource address>" for destroys of objects
		// that are no longer in configuration, so include identifying context here.
		name, _ := d.GetOk("name")
		if nameStr, ok := name.(string); ok && nameStr != "" {
			return diag.FromErr(fmt.Errorf("%w alkira_service_infoblox (name=%q id=%s)", err, nameStr, d.Id()))
		}
		return diag.FromErr(fmt.Errorf("%w alkira_service_infoblox (id=%s)", err, d.Id()))
	}

	d.SetId("")

	// Handle validation errors
	if client.Validate && valErr != nil {
		return diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "VALIDATION (DELETE) FAILED",
			Detail:   fmt.Sprintf("%s", valErr),
		}}
	}

	if client.Provision && provErr != nil {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "PROVISION (DELETE) FAILED",
			Detail:   fmt.Sprintf("%s", provErr),
		}}
	}

	return nil
}

func generateInfobloxRequest(d *schema.ResourceData, m interface{}) (*alkira.ServiceInfoblox, error) {
	client := m.(*alkira.AlkiraClient)

	// Segment lookups run before any credential is created below, so a bad
	// segment_id orphans none.
	segmentNames, err := convertSegmentIdsToSegmentNames(d.Get("segment_ids").(*schema.Set), m)

	if err != nil {
		return nil, err
	}

	//Create Infoblox Service Credential
	name := d.Get("name").(string)
	nameWithSuffix := name + randomNameSuffix()
	shared_secret := d.Get("shared_secret").(string)

	// NIOS-X-only service: no Alkira-hosted grid, so grid-master / shared-secret
	// credentials must not be created or referenced (TPS rejects them).
	instanceSet := d.Get("instance").([]interface{})
	niosxOnly := len(instanceSet) > 0
	for _, i := range instanceSet {
		cfg := i.(map[string]interface{})
		if p, _ := cfg["platform"].(string); p != "NIOS_X" {
			niosxOnly = false
			break
		}
	}

	// After an import shared_secret is not in state and its diff is
	// suppressed, so keep the existing credential. An unchanged secret keeps
	// it too, instead of creating a new credential on every update.
	infobloxCredentialId := d.Get("shared_secret_credential_id").(string)
	if niosxOnly || (shared_secret == "" && d.HasChange("shared_secret")) {
		infobloxCredentialId = ""
	}

	if shared_secret != "" && !niosxOnly &&
		(infobloxCredentialId == "" || d.HasChange("shared_secret")) {
		infobloxCredentialId, err = client.CreateCredential(
			nameWithSuffix,
			alkira.CredentialTypeInfoblox,
			&alkira.CredentialInfoblox{SharedSecret: shared_secret},
			0,
		)

		if err != nil {
			return nil, err
		}
	}

	//Parse Grid Master
	gmSet := d.Get("grid_master").([]interface{})
	var gridMaster *alkira.InfobloxGridMaster
	if niosxOnly {
		// Send name only; no ip and no credential ids. TPS rejects a
		// NIOS-X-only service whose gridMaster carries any of those.
		gridMaster = &alkira.InfobloxGridMaster{}
		if len(gmSet) == 1 {
			cfg := gmSet[0].(map[string]interface{})
			gridMaster.Name, _ = cfg["name"].(string)
		}
	} else {
		gridMaster, err = expandInfobloxGridMaster(gmSet, infobloxCredentialId, m)
		if err != nil {
			return nil, err
		}
	}

	//Parse Instances
	// Old state is needed to remap id/credential_id by hostname — Terraform's
	// positional TypeList diff shifts them onto the wrong element when an
	// instance is inserted/removed mid-list.
	oldInstanceListRaw, _ := d.GetChange("instance")
	instanceList := d.Get("instance").([]interface{})
	instances, err := expandInfobloxInstances(instanceList, oldInstanceListRaw.([]interface{}), m)
	if err != nil {
		return nil, err
	}

	//Parse Anycast
	anycast, err := expandInfobloxAnycast(d.Get("anycast").(*schema.Set))
	if err != nil {
		return nil, err
	}

	return &alkira.ServiceInfoblox{
		AnyCast:          *anycast,
		BillingTags:      convertTypeSetToIntList(d.Get("billing_tag_ids").(*schema.Set)),
		Cxp:              d.Get("cxp").(string),
		Description:      d.Get("description").(string),
		GlobalCidrListId: d.Get("global_cidr_list_id").(int),
		GridMaster:       *gridMaster,
		Instances:        instances,
		LicenseType:      d.Get("license_type").(string),
		Name:             name,
		Segments:         segmentNames,
		ServiceGroupName: d.Get("service_group_name").(string),
		Size:             d.Get("size").(string),
		AllowListId:      d.Get("allow_list_id").(int),
	}, nil
}
