package alkira

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// setInstance set instance block values
func setInstance(d *schema.ResourceData, service *alkira.ServiceFortinet) {
	var instances []map[string]interface{}

	//
	// Go through all instance blocks from the config firstly to find a
	// match, instance's ID should be uniquely identifying an instance
	// block.
	//
	// On the first read call at the end of the create call, Terraform
	// didn't track any instance IDs yet.
	//
	for _, instance := range d.Get("instances").([]interface{}) {
		instanceConfig := instance.(map[string]interface{})

		for _, info := range service.Instances {

			if instanceConfig["id"].(int) == info.Id ||
				instanceConfig["name"].(string) == info.Name {

				log.Printf("[DEBUG] Found instance [%v|%v]", info.Id, info.Name)
				instance := map[string]interface{}{
					"id":                    info.Id,
					"credential_id":         info.CredentialId,
					"name":                  info.Name,
					"license_key_file_path": instanceConfig["license_key_file_path"].(string),
					"license_key":           instanceConfig["license_key"].(string),
					"flex_token":            instanceConfig["flex_token"].(string),
					"serial_number":         info.SerialNumber,
				}

				instances = append(instances, instance)
				break
			}
		}
	}

	//
	// Go through all instances from the API response one more
	// time to find any instance that has not been tracked from Terraform
	// config.
	//
	for _, info := range service.Instances {
		new := true

		// Check if the instance already exists in the Terraform config
		for _, instance := range d.Get("instances").([]interface{}) {
			instanceConfig := instance.(map[string]interface{})

			if instanceConfig["id"].(int) == info.Id ||
				instanceConfig["name"].(string) == info.Name {
				new = false
				break
			}
		}

		// If the instance is new, add it to the tail of the list,
		// this will generate a diff
		if new {
			i := map[string]interface{}{
				"id":            info.Id,
				"credential_id": info.CredentialId,
				"name":          info.Name,
				"serial_number": info.SerialNumber,
			}
			instances = append(instances, i)
		}
	}

	d.Set("instances", instances)
}

// expandFortinetInstances expand instance blocks to construct the request payload
func expandFortinetInstances(licenseType string, scheme string, in []interface{}, m interface{}) ([]alkira.FortinetInstance, error) {
	client := m.(*alkira.AlkiraClient)

	if in == nil || len(in) == 0 {
		log.Printf("[DEBUG] invalid Fortinet instance input")
		return nil, errors.New("ERROR: Invalid fortinet instance input")
	}

	instances := make([]alkira.FortinetInstance, len(in))
	for i, instance := range in {
		var licenseKeyPath string
		var licenseKeyLiteral string
		var flexToken string

		r := alkira.FortinetInstance{}
		instanceCfg := instance.(map[string]interface{})

		if v, ok := instanceCfg["id"].(int); ok {
			r.Id = v
		}
		if v, ok := instanceCfg["name"].(string); ok {
			r.Name = v
			r.HostName = v
		}
		if v, ok := instanceCfg["serial_number"].(string); ok {
			r.SerialNumber = v
		}
		if v, ok := instanceCfg["license_key_file_path"].(string); ok {
			licenseKeyPath = v
		}
		if v, ok := instanceCfg["license_key"].(string); ok {
			licenseKeyLiteral = v
		}
		if v, ok := instanceCfg["flex_token"].(string); ok {
			flexToken = v
		}
		if v, ok := instanceCfg["credential_id"].(string); ok {
			if v == "" {
				credentialId, err := createFortinetInstanceCredential(client, r.Name, licenseType, scheme, licenseKeyLiteral, licenseKeyPath, flexToken)
				if err != nil {
					return nil, err
				}

				r.CredentialId = credentialId
			} else {
				r.CredentialId = v
			}
		}
		instances[i] = r
	}

	return instances, nil
}

// UNUSED: Commented out to suppress linter warnings
// func expandFortinetZone(in *schema.Set) map[string][]string {
// 	zonesToGroups := make(map[string][]string)
//
// 	for _, zone := range in.List() {
// 		zoneCfg := zone.(map[string]interface{})
// 		var name *string
// 		var groups []string
//
// 		if v, ok := zoneCfg["name"].(string); ok {
// 			name = &v
// 		}
//
// 		if v, ok := zoneCfg["groups"].([]interface{}); ok {
// 			groups = convertTypeListToStringList(v)
// 		}
//
// 		zonesToGroups[*name] = groups
// 	}
//
// 	return zonesToGroups
// }

// createFortinetCredential
func createFortinetCredential(d *schema.ResourceData, c *alkira.AlkiraClient) (string, error) {

	log.Printf("[INFO] Creating Fortinet Credential")

	credentialName := d.Get("name").(string) + "_" + randomNameSuffix()
	d.Set("credential_name", credentialName)

	credential := alkira.CredentialFortinet{
		UserName:            d.Get("username").(string),
		Password:            d.Get("password").(string),
		AlkiraAdminPassword: d.Get("alkira_admin_password").(string),
	}

	return c.CreateCredential(credentialName, alkira.CredentialTypeFortinet, credential, 0)
}

// updateFortinetCredential update credential when username or password has changes
func updateFortinetCredential(d *schema.ResourceData, c *alkira.AlkiraClient) error {
	if d.HasChanges("username", "password", "alkira_admin_password") {
		log.Printf("[INFO] Fortinet credential has changed")

		if d.Get("credential_id") == nil {
			return errors.New("credential_id is empty when updating fortinet credential")
		} else {
			if d.Get("credential_name") == nil {
				return errors.New("credential_name is empty when updating fortinet credential")
			}

			credentialName := d.Get("credential_name").(string)
			credentialId := d.Get("credential_id").(string)

			credential := alkira.CredentialFortinet{
				UserName:            d.Get("username").(string),
				Password:            d.Get("password").(string),
				AlkiraAdminPassword: d.Get("alkira_admin_password").(string),
			}

			return c.UpdateCredential(credentialId, credentialName, alkira.CredentialTypeFortinet, credential, 0)
		}
	}
	return nil
}

// UNUSED: Commented out to suppress linter warnings
// // deleteFortinetCredential
// func deleteFortinetCredential(id string, c *alkira.AlkiraClient) error {
//
// 	log.Printf("[INFO] Deleting Fortinet Credential")
// 	return c.DeleteCredential(id, alkira.CredentialTypeFortinet)
// }

// buildFortinetInstanceCredential builds the instance credential payload.
// It returns nil when the instance needs no credential (PAY_AS_YOU_GO
// without a license key). For BRING_YOUR_OWN, the credential scheme comes
// from the service license_scheme.
func buildFortinetInstanceCredential(licenseType string, scheme string, licenseKey string, licenseKeyPath string, flexToken string) (*alkira.CredentialFortinetInstance, error) {

	if licenseType == "PAY_AS_YOU_GO" {
		// Scheme and flex token apply to BRING_YOUR_OWN only
		scheme = ""
		flexToken = ""

		if licenseKey == "" && licenseKeyPath == "" {
			return nil, nil
		}
	} else if scheme == "POINT_BASED" {
		if flexToken == "" {
			return nil, errors.New("'flex_token' must be provided for each instance when 'license_scheme' is POINT_BASED")
		}
	} else if flexToken != "" {
		return nil, errors.New("'flex_token' is only valid when 'license_scheme' is POINT_BASED")
	}

	// A literal license_key takes precedence over license_key_file_path
	if licenseKey == "" && licenseKeyPath != "" {
		if _, err := os.Stat(licenseKeyPath); errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("file not found at %s: %w", licenseKeyPath, err)
		}

		b, err := os.ReadFile(licenseKeyPath)
		if err != nil {
			return nil, err
		}
		licenseKey = string(b)

		if licenseKey == "" {
			return nil, errors.New("'license_key' of 'service_fortinet_instance' is invalid")
		}
	}

	if scheme != "POINT_BASED" && licenseKey == "" {
		return nil, errors.New("either 'license_key' or 'license_key_file_path' must be provided")
	}

	return &alkira.CredentialFortinetInstance{
		LicenseType: licenseType,
		LicenseKey:  licenseKey,
		Scheme:      scheme,
		FlexToken:   flexToken,
	}, nil
}

// createFortinetInstanceCredential creates the instance credential and
// returns its ID, or "" when the instance needs no credential.
func createFortinetInstanceCredential(c *alkira.AlkiraClient, name string, licenseType string, scheme string, licenseKey string, licenseKeyPath string, flexToken string) (string, error) {

	log.Printf("[INFO] Creating Fortinet Instance Credential")

	credential, err := buildFortinetInstanceCredential(licenseType, scheme, licenseKey, licenseKeyPath, flexToken)
	if err != nil || credential == nil {
		return "", err
	}

	return c.CreateCredential(
		name+randomNameSuffix(),
		alkira.CredentialTypeFortinetInstance,
		*credential,
		0)
}

// fortinetSegments holds the segment names a fortinet request needs.
// resolveFortinetSegments runs before any credential is created, so a
// rejected segment_id leaves no orphaned credential behind.
type fortinetSegments struct {
	managementServerSegment string
	segments                []string
	segmentOptions          alkira.SegmentNameToZone
}

// resolveFortinetSegments looks up every segment the request references.
func resolveFortinetSegments(d *schema.ResourceData, m interface{}) (*fortinetSegments, error) {

	mgmtSegName, err := getSegmentNameById(d.Get("management_server_segment_id").(string), m)
	if err != nil {
		return nil, err
	}

	// Convert segment IDs to segment names
	segmentNames, err := convertSegmentIdsToSegmentNames(d.Get("segment_ids").(*schema.Set), m)

	if err != nil {
		return nil, err
	}

	segmentOptions, err := expandSegmentOptions(d.Get("segment_options").(*schema.Set), m)

	if err != nil {
		return nil, err
	}

	return &fortinetSegments{
		managementServerSegment: mgmtSegName,
		segments:                segmentNames,
		segmentOptions:          segmentOptions,
	}, nil
}

func generateFortinetRequest(d *schema.ResourceData, m interface{}, segments *fortinetSegments) (*alkira.ServiceFortinet, error) {

	billingTagIds := convertTypeSetToIntList(d.Get("billing_tag_ids").(*schema.Set))

	managementServer := &alkira.FortinetManagmentServer{
		IpAddress: d.Get("management_server_ip").(string),
		Segment:   segments.managementServerSegment,
	}

	instances, err := expandFortinetInstances(
		d.Get("license_type").(string),
		d.Get("license_scheme").(string),
		d.Get("instances").([]interface{}),
		m,
	)
	if err != nil {
		return nil, err
	}

	service := &alkira.ServiceFortinet{
		AllowList:        convertTypeSetToStringList(d.Get("allow_list").(*schema.Set)),
		AutoScale:        d.Get("auto_scale").(string),
		BillingTags:      billingTagIds,
		CredentialId:     d.Get("credential_id").(string),
		Cxp:              d.Get("cxp").(string),
		Instances:        instances,
		LicenseType:      d.Get("license_type").(string),
		Scheme:           d.Get("license_scheme").(string),
		ManagementServer: managementServer,
		MaxInstanceCount: d.Get("max_instance_count").(int),
		MinInstanceCount: d.Get("min_instance_count").(int),
		Name:             d.Get("name").(string),
		Segments:         segments.segments,
		SegmentOptions:   segments.segmentOptions,
		Size:             d.Get("size").(string),
		TunnelProtocol:   d.Get("tunnel_protocol").(string),
		Version:          d.Get("version").(string),
		Description:      d.Get("description").(string),
	}

	return service, nil
}
