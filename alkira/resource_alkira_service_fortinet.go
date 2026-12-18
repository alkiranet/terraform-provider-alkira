package alkira

import (
	"context"
	"fmt"

	"github.com/alkiranet/alkira-client-go/alkira"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlkiraServiceFortinet() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage Fortinet firewall.",
		CreateContext: resourceFortinetCreate,
		ReadContext:   resourceFortinetRead,
		UpdateContext: warnOnFailedStateUpdate(resourceFortinetUpdate),
		DeleteContext: resourceFortinetDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			client := m.(*alkira.AlkiraClient)

			old, _ := d.GetChange("provision_state")

			if client.Provision && old == "FAILED" {
				d.SetNew("provision_state", "SUCCESS")
			}

			return nil
		},
		Importer: &schema.ResourceImporter{
			StateContext: importWithReadValidation(resourceFortinetRead),
		},
		Schema: map[string]*schema.Schema{
			"allow_list": {
				Description: "Management-access allow-list of IPv4 CIDRs or " +
					"IP addresses. When set, only these sources can reach " +
					"the management interface of the service instances.",
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validateIPv4CidrOrIP,
				},
			},
			"auto_scale": {
				Description: "Whether enable auto scale for Fortinet firewall. " +
					"It could be either `ON` and `OFF`. Default value is `OFF`.",
				Type:     schema.TypeString,
				Optional: true,
				Default:  "OFF",
				ValidateFunc: validation.StringInSlice([]string{
					"ON", "OFF"}, false),
			},
			"billing_tag_ids": {
				Description: "IDs of billing tags to associate with " +
					"the service.",
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"credential_name": {
				Description: "Name of Fortinet Firewall credential managed " +
					"by credential resource.",
				Type:     schema.TypeString,
				Computed: true,
			},
			"credential_id": {
				Description: "ID of Fortinet Firewall credential managed " +
					"by credential resource.",
				Type:     schema.TypeString,
				Computed: true,
			},
			"alkira_admin_password": {
				Description: "Customer-supplied alkira-admin password. " +
					"Used to authenticate against the FortiGate during first-time provisioning. " +
					"Once provisioned, this field is for record-keeping only — Alkira does not " +
					"rotate the password on deployed FortiGate instances. To change the password " +
					"after provisioning, update the FortiGate side independently, then update " +
					"this field to match.",
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"cxp": {
				Description: "The CXP where the service should be provisioned.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"provision_state": {
				Description: "The provision state of the resource.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"username": {
				Description: "Fortinet username. The field could not be updated " +
					"after creation.",
				Type:     schema.TypeString,
				Optional: true,
			},
			"password": {
				Description: "Fortinet password.",
				Type:        schema.TypeString,
				Sensitive:   true,
				Optional:    true,
			},
			"instances": {
				Type:     schema.TypeList,
				Required: true,
				Description: "An array containing properties for each Fortinet " +
					"Firewall instance that needs to be deployed. The number of " +
					"instances should be equal to `max_instance_count`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Description: "The name of the Fortinet Firewall " +
								"instance.",
							Type:     schema.TypeString,
							Optional: true,
						},
						"license_key_file_path": {
							Description: "Fortinet license key file path. The path to the desired " +
								"license key. \n\n\nThere are two options for providing the required " +
								"license key for Fortinet instance credentials. You can either input " +
								"the value directly into the `license_key` field or provide the file " +
								"path for the license key file using the `license_key_file_path`. " +
								"Either `license_key` or `license_key_file_path` must have an input. " +
								"If both are provided, the Alkira provider will treat the `license_key` " +
								"field with precedence.",
							Type:     schema.TypeString,
							Optional: true,
						},
						"license_key": {
							Description: "The Fortinet license key literal. You may copy and " +
								"paste the contents of your license key here. You may also use " +
								"terraform's built in `file` helper function as a literal input " +
								"for `license_key`. Ex: `license_key = file('/path/to/license/file')`" +
								"the `file` helper function will copy the contents of your file " +
								"and place them as literal data into your configuration. \n\n\n" +
								"Instead of using this field you may also use `license_key_file_path`" +
								"to simply place the path to the license key file you'd like to use. ",
							Type:      schema.TypeString,
							Sensitive: true,
							Optional:  true,
						},
						"flex_token": {
							Description: "The FortiFlex token of the Fortinet Firewall " +
								"instance. Used only when `license_type` is `BRING_YOUR_OWN` " +
								"and `license_scheme` is `POINT_BASED`, and required in that " +
								"case. Not allowed for `BRING_YOUR_OWN` with `license_scheme` " +
								"`TERM_BASED`. Ignored for `PAY_AS_YOU_GO`. The token is sent only " +
								"when the instance credential is created. Changing it on an " +
								"existing instance does not update the credential.",
							Type:      schema.TypeString,
							Sensitive: true,
							Optional:  true,
						},
						"serial_number": {
							Description: "The serial_number of the Fortinet Firewall instance. " +
								"Required only when `license_type` is `BRING_YOUR_OWN.",
							Type:     schema.TypeString,
							Optional: true,
						},
						"credential_id": {
							Description: "The ID of the Fortinet Firewall instance credentials. " +
								"Required only when `license_type` is `BRING_YOUR_OWN`.",
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Description: "The ID of the Fortinet Firewall instance.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
					},
				},
			},
			"license_type": {
				Description: "Fortinet license type, either `BRING_YOUR_OWN`" +
					"or `PAY_AS_YOU_GO`.",
				Type:     schema.TypeString,
				Required: true,
				ValidateFunc: validation.StringInSlice([]string{
					"BRING_YOUR_OWN", "PAY_AS_YOU_GO"},
					false,
				),
			},
			"license_scheme": {
				Description: "The license scheme tells more about BYOL license " +
					"method. `POINT_BASED` scheme refers to FortiFlex license " +
					"whereas `TERM_BASED` refers to regular BYOL.",
				Type:     schema.TypeString,
				Optional: true,
				Default:  "TERM_BASED",
				ValidateFunc: validation.StringInSlice([]string{
					"POINT_BASED", "TERM_BASED"},
					false,
				),
			},
			"management_server_ip": {
				Description: "The IP addresses used to access the management " +
					"server.",
				Type:     schema.TypeString,
				Optional: true,
			},
			"management_server_segment_id": {
				Description: "The segment ID used to access the management " +
					"server. This segment must be present in the list of " +
					"segments assigned to this Fortinet Firewall service.",
				Type:     schema.TypeString,
				Required: true,
			},
			"max_instance_count": {
				Description: "The maximum number of Fortinet Firewall instances " +
					"that should be deployed. `max_instance_count` must be " +
					"greater than or equal to `min_instance_count`.",
				Type:     schema.TypeInt,
				Required: true,
			},
			"min_instance_count": {
				Description: "The minimum number of Fortinet Firewall instances " +
					"that should be deployed.",
				Type:     schema.TypeInt,
				Optional: true,
				Default:  0,
			},
			"name": {
				Description: "Name of the Fortinet Firewall service.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"description": {
				Description: "The description of the service.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"segment_ids": {
				Description: "IDs of segments associated with the service.",
				Type:        schema.TypeSet,
				Required:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"segment_options": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "The segment options as used by your Fortinet firewall.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"segment_id": {
							Description: "The ID of the segment.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"zone_name": {
							Description: "The name of the associated zone.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"groups": {
							Description: "The list of groups associated with " +
								"the zone.",
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"size": {
				Description: "The size of the service, one of `SMALL`, " +
					"`MEDIUM`, `LARGE`, `2LARGE`, `5LARGE`.",
				Type:     schema.TypeString,
				Required: true,
			},
			"tunnel_protocol": {
				Description: "Tunnel Protocol. The default value is `IPSEC`. " +
					"it could be either `IPSEC` or `GRE`.",
				Type:     schema.TypeString,
				Optional: true,
				Default:  "IPSEC",
				ValidateFunc: validation.StringInSlice([]string{
					"IPSEC", "GRE"}, false),
			},
			"version": {
				Description: "The version of the Fortinet Firewall. Please " +
					"check Alkira Portal for all supported versions.",
				Type:     schema.TypeString,
				Required: true,
			},
		},
	}
}

func resourceFortinetCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceFortinet(m.(*alkira.AlkiraClient))

	segments, err := resolveFortinetSegments(d, m)
	if err != nil {
		return diag.FromErr(err)
	}

	// Create fortinet service credentials
	credentialId, err := createFortinetCredential(d, client)
	if err != nil {
		return diag.FromErr(err)
	}
	d.Set("credential_id", credentialId)

	// Construct request
	request, err := generateFortinetRequest(d, m, segments)

	if err != nil {
		return diag.FromErr(err)
	}

	// Send create request
	response, provState, err, valErr, provErr := api.Create(request)

	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(string(response.Id))

	if client.Validate && valErr != nil {
		var diags diag.Diagnostics
		readDiags := resourceFortinetRead(ctx, d, m)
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

	return resourceFortinetRead(ctx, d, m)
}

func resourceFortinetRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceFortinet(m.(*alkira.AlkiraClient))

	f, provState, err := api.GetById(d.Id())

	if err != nil {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "FAILED TO GET RESOURCE",
			Detail:   fmt.Sprintf("%s", err),
		}}
	}

	d.Set("allow_list", f.AllowList)
	d.Set("auto_scale", f.AutoScale)
	d.Set("billing_tag_ids", f.BillingTags)
	d.Set("credential_id", f.CredentialId)
	d.Set("cxp", f.Cxp)
	d.Set("license_type", f.LicenseType)
	d.Set("license_scheme", f.Scheme)
	d.Set("max_instance_count", f.MaxInstanceCount)
	d.Set("min_instance_count", f.MinInstanceCount)
	d.Set("name", f.Name)
	d.Set("segment_options", deflateSegmentOptions(f.SegmentOptions))
	d.Set("size", f.Size)
	d.Set("tunnel_protocol", f.TunnelProtocol)
	d.Set("version", f.Version)
	d.Set("description", f.Description)

	// Set management server segment

	if f.ManagementServer != nil {
		d.Set("management_server_ip", f.ManagementServer.IpAddress)
		managementServerSegmentId, err := getSegmentIdByName(f.ManagementServer.Segment, m)
		if err != nil {
			return diag.FromErr(err)
		}
		d.Set("management_server_segment_id", managementServerSegmentId)
	}
	// Set segments
	segmentIds, err := convertSegmentNamesToSegmentIds(f.Segments, m)

	if err != nil {
		return diag.FromErr(err)
	}

	// Checked: a type mismatch against the schema here is a provider bug the
	// SDK would otherwise log and drop, which is how this went unnoticed.
	if err := d.Set("segment_ids", segmentIds); err != nil {
		return diag.FromErr(err)
	}

	// Set instances
	setInstance(d, f)

	// Set provision state
	if client.Provision && provState != "" {
		d.Set("provision_state", provState)
	}

	return nil
}

func resourceFortinetUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceFortinet(m.(*alkira.AlkiraClient))

	segments, err := resolveFortinetSegments(d, m)
	if err != nil {
		return diag.FromErr(err)
	}

	// Update fortinet service credential
	err = updateFortinetCredential(d, client)
	if err != nil {
		return diag.FromErr(err)
	}

	// Construct request
	request, err := generateFortinetRequest(d, m, segments)

	if err != nil {
		return diag.FromErr(err)
	}

	// UPDATE
	provState, err, valErr, provErr := api.Update(d.Id(), request)

	if err != nil {
		return diag.FromErr(err)
	}

	if client.Validate && valErr != nil {
		var diags diag.Diagnostics
		readDiags := resourceFortinetRead(ctx, d, m)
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

	return nil
}

func resourceFortinetDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	client := m.(*alkira.AlkiraClient)
	api := alkira.NewServiceFortinet(m.(*alkira.AlkiraClient))

	_, err, valErr, provErr := api.Delete(d.Id())

	if err != nil {
		// Terraform may not print "with <resource address>" for destroys of objects
		// that are no longer in configuration, so include identifying context here.
		name, _ := d.GetOk("name")
		if nameStr, ok := name.(string); ok && nameStr != "" {
			return diag.FromErr(fmt.Errorf("%w alkira_service_fortinet (name=%q id=%s)", err, nameStr, d.Id()))
		}
		return diag.FromErr(fmt.Errorf("%w alkira_service_fortinet (id=%s)", err, d.Id()))
	}

	d.SetId("")

	if client.Validate && valErr != nil {
		return diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "VALIDATION (DELETE) FAILED",
			Detail:   fmt.Sprintf("%s", valErr),
		}}
	}

	// Check provision state
	if client.Provision && provErr != nil {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "PROVISION (DELETE) FAILED",
			Detail:   fmt.Sprintf("%s", provErr),
		}}
	}

	return nil
}
