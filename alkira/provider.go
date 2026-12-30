package alkira

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/alkiranet/alkira-client-go/alkira"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns a schema.Provider for Alkira.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"portal": {
				Description: "The URL for Alkira Custom Portal.",
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: envDefaultFunc("ALKIRA_PORTAL"),
			},
			"username": {
				Description: "Your username. If this is not provided then " +
					"`api_key` must have a value.",
				Type:        schema.TypeString,
				Optional:    true,
				Deprecated:  "Use `api_key` instead. Username/password authentication will be removed in a future major release.",
				DefaultFunc: envDefaultFunc("ALKIRA_USERNAME"),
			},
			"password": {
				Description: "Your Tenant Password. If this is not provided " +
					"then `api_key` must have a value.",
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				Deprecated:  "Use `api_key` instead. Username/password authentication will be removed in a future major release.",
				DefaultFunc: envDefaultFunc("ALKIRA_PASSWORD"),
			},
			"api_key": {
				Description: "Your Alkira API key. This is the recommended " +
					"authentication method. API keys can be managed from " +
					"Portal -> Settings -> User Management.",
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: envDefaultFunc("ALKIRA_API_KEY"),
			},
			"provision": {
				Description: "With provision or not.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				DefaultFunc: envDefaultFunc("ALKIRA_PROVISION"),
			},
			"validation": {
				Description: "Asynchronous validations.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				DefaultFunc: envDefaultFunc("ALKIRA_ASYNC_VAL"),
			},
			"serialization_enabled": {
				Description: "Enable API serialization. Enabled by default.",
				Type:        schema.TypeBool,
				Optional:    true,
				DefaultFunc: boolEnvDefaultFunc("ALKIRA_API_SERIALIZATION_ENABLED", true),
			},
			"serialization_timeout": {
				Description: "API serialization timeout in seconds.",
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     120,
				DefaultFunc: envDefaultFunc("ALKIRA_API_SERIALIZATION_TIMEOUT"),
			},
		},

		ResourcesMap: map[string]*schema.Resource{
			"alkira_lumen_intelligent_gateway":                                   resourceAlkiraLumenIntelligentGateway(),
			"alkira_billing_tag":                                                 resourceAlkiraBillingTag(),
			"alkira_byoip_prefix":                                                resourceAlkiraByoipPrefix(),
			"alkira_cloudvisor_account":                                          resourceAlkiraCloudVisorAccount(),
			"alkira_connector_akamai_prolexic":                                   resourceAlkiraConnectorAkamaiProlexic(),
			"alkira_connector_aruba_edge":                                        resourceAlkiraConnectorArubaEdge(),
			"alkira_connector_aws_dx":                                            resourceAlkiraConnectorAwsDx(),
			"alkira_connector_aws_tgw":                                           resourceAlkiraConnectorAwsTgw(),
			"alkira_connector_aws_vpc":                                           resourceAlkiraConnectorAwsVpc(),
			"alkira_connector_azure_vhub":                                        resourceAlkiraConnectorAzureVhub(),
			"alkira_connector_azure_vnet":                                        resourceAlkiraConnectorAzureVnet(),
			"alkira_connector_azure_vnet_third_party":                            resourceAlkiraConnectorAzureVnetThirdParty(),
			"alkira_connector_azure_expressroute":                                resourceAlkiraConnectorAzureExpressRoute(),
			"alkira_connector_cisco_sdwan":                                       resourceAlkiraConnectorCiscoSdwan(),
			"alkira_connector_fortinet_sdwan":                                    resourceAlkiraConnectorFortinetSdwan(),
			"alkira_connector_prisma_sdwan":                                      resourceAlkiraConnectorPrismaSDWAN(),
			"alkira_connector_meraki_sdwan":                                      resourceAlkiraConnectorMerakiSDWAN(),
			"alkira_connector_juniper_sdwan":                                     resourceAlkiraConnectorJuniperSdwan(),
			"alkira_connector_gcp_vpc":                                           resourceAlkiraConnectorGcpVpc(),
			"alkira_connector_gcp_interconnect":                                  resourceAlkiraConnectorGcpInterconnect(),
			"alkira_connector_lumen_intelligent_gateway":                         resourceAlkiraConnectorLumenIntelligentGateway(),
			"alkira_connector_oci_vcn":                                           resourceAlkiraConnectorOciVcn(),
			"alkira_connector_internet_exit":                                     resourceAlkiraConnectorInternetExit(),
			"alkira_connector_ipsec":                                             resourceAlkiraConnectorIPSec(),
			"alkira_connector_ipsec_adv":                                         resourceAlkiraConnectorIPSecAdv(),
			"alkira_connector_ipsec_tunnel_profile":                              resourceAlkiraConnectorIpsecTunnelProfile(),
			"alkira_connector_remote_access":                                     resourceAlkiraConnectorRemoteAccess(),
			"alkira_connector_versa_sdwan":                                       resourceAlkiraConnectorVersaSdwan(),
			"alkira_connector_vmware_sdwan":                                      resourceAlkiraConnectorVmwareSdwan(),
			"alkira_credential_aws_vpc":                                          resourceAlkiraCredentialAwsVpc(),
			"alkira_credential_azure_vnet":                                       resourceAlkiraCredentialAzureVnet(),
			"alkira_credential_gcp_vpc":                                          resourceAlkiraCredentialGcpVpc(),
			"alkira_credential_oci_vcn":                                          resourceAlkiraCredentialOciVcn(),
			"alkira_credential_prisma_sdwan":                                     resourceAlkiraCredentialPrismaSDWAN(),
			"alkira_credential_ssh_key_pair":                                     resourceAlkiraCredentialSshKeyPair(),
			"alkira_service_f5_vserver_endpoint":                                 resourceAlkiraServiceF5vServerEndpoint(),
			"alkira_flow_collector":                                              resourceAlkiraFlowCollector(),
			"alkira_gcp_dedicated_interconnect":                                  resourceAlkiraGcpDedicatedInterconnect(),
			"alkira_group":                                                       resourceAlkiraGroup(),
			"alkira_group_user":                                                  resourceAlkiraGroupUser(),
			"alkira_group_direct_inter_connector":                                resourceAlkiraDirectInterConnectorGroup(),
			"alkira_internet_application":                                        resourceAlkiraInternetApplication(),
			"alkira_ip_reservation":                                              resourceAlkiraIpReservation(),
			"alkira_list_as_path":                                                resourceAlkiraListAsPath(),
			"alkira_list_community":                                              resourceAlkiraListCommunity(),
			"alkira_list_dns_server":                                             resourceAlkiraListDnsServer(),
			"alkira_list_extended_community":                                     resourceAlkiraListExtendedCommunity(),
			"alkira_list_global_cidr":                                            resourceAlkiraListGlobalCidr(),
			"alkira_list_policy_fqdn":                                            resourceAlkiraListPolicyFqdn(),
			"alkira_list_udr":                                                    resourceAlkiraListUdr(),
			"alkira_peering_gateway_aws_tgw":                                     resourceAlkiraPeeringGatewayAwsTgw(),
			"alkira_peering_gateway_aws_tgw_attachment":                          resourceAlkiraPeeringGatewayAwsTgwAttachment(),
			"alkira_peering_gateway_azure_vnet_third_party_connector_attachment": resourceAlkiraPeeringGatewayAzureVnetThirdPartyConnectorAttachment(),
			"alkira_peering_gateway_cxp":                                         resourceAlkiraPeeringGatewayCxp(),
			"alkira_policy":                                                      resourceAlkiraPolicy(),
			"alkira_policy_nat":                                                  resourceAlkiraPolicyNat(),
			"alkira_policy_nat_rule":                                             resourceAlkiraPolicyNatRule(),
			"alkira_policy_prefix_list":                                          resourceAlkiraPolicyPrefixList(),
			"alkira_policy_inter_cxp_routing":                                    resourceAlkiraPolicyInterCxpRouting(),
			"alkira_policy_routing":                                              resourceAlkiraPolicyRouting(),
			"alkira_policy_rule":                                                 resourceAlkiraPolicyRule(),
			"alkira_policy_rule_list":                                            resourceAlkiraPolicyRuleList(),
			"alkira_probe_http":                                                  resourceAlkiraProbeHTTP(),
			"alkira_probe_https":                                                 resourceAlkiraProbeHTTPS(),
			"alkira_probe_tcp":                                                   resourceAlkiraProbeTCP(),
			"alkira_segment":                                                     resourceAlkiraSegment(),
			"alkira_segment_resource":                                            resourceAlkiraSegmentResource(),
			"alkira_segment_resource_share":                                      resourceAlkiraSegmentResourceShare(),
			"alkira_service_checkpoint":                                          resourceAlkiraCheckpoint(),
			"alkira_service_cisco_ftdv":                                          resourceAlkiraServiceCiscoFTDv(),
			"alkira_service_fortinet":                                            resourceAlkiraServiceFortinet(),
			"alkira_service_f5_lb":                                               resourceAlkiraF5LoadBalancer(),
			"alkira_service_infoblox":                                            resourceAlkiraInfoblox(),
			"alkira_service_zscaler":                                             resourceAlkiraServiceZscaler(),
			"alkira_service_pan":                                                 resourceAlkiraServicePan(),
			"alkira_network_entity_scale_options":                                resourceAlkiraNetworkEntityScaleOptions(),
			"alkira_service_bluecat":                                             resourceAlkiraBluecat(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"alkira_lumen_intelligent_gateway":                                   dataSourceAlkiraLumenIntelligentGateway(),
			"alkira_billing_tag":                                                 dataSourceAlkiraBillingTag(),
			"alkira_byoip_prefix":                                                dataSourceAlkiraByoipPrefix(),
			"alkira_byoip":                                                       dataSourceAlkiraByoip(),
			"alkira_credential":                                                  dataSourceAlkiraCredential(),
			"alkira_connector_akamai_prolexic":                                   dataSourceAlkiraConnectorAkamaiProlexic(),
			"alkira_connector_aruba_edge":                                        dataSourceAlkiraConnectorArubaEdge(),
			"alkira_connector_aws_tgw":                                           dataSourceAlkiraConnectorAwsTgw(),
			"alkira_connector_aws_vpc":                                           dataSourceAlkiraConnectorAwsVpc(),
			"alkira_connector_azure_expressroute":                                dataSourceAlkiraConnectorAzureExpressRoute(),
			"alkira_connector_azure_vhub":                                        dataSourceAlkiraConnectorAzureVhub(),
			"alkira_connector_azure_vnet":                                        dataSourceAlkiraConnectorAzureVnet(),
			"alkira_connector_azure_vnet_third_party":                            dataSourceAlkiraConnectorAzureVnetThirdParty(),
			"alkira_connector_cisco_sdwan":                                       dataSourceAlkiraConnectorCiscoSdwan(),
			"alkira_connector_prisma_sdwan":                                      dataSourceAlkiraConnectorPrismaSDWAN(),
			"alkira_connector_meraki_sdwan":                                      dataSourceAlkiraConnectorMerakiSDWAN(),
			"alkira_connector_juniper_sdwan":                                     dataSourceAlkiraConnectorJuniperSdwan(),
			"alkira_connector_gcp_vpc":                                           dataSourceAlkiraConnectorGcpVpc(),
			"alkira_connector_gcp_interconnect":                                  dataSourceAlkiraConnectorGcpInterconnect(),
			"alkira_connector_lumen_intelligent_gateway":                         dataSourceAlkiraConnectorLumenIntelligentGateway(),
			"alkira_connector_internet_exit":                                     dataSourceAlkiraConnectorInternetExit(),
			"alkira_connector_ipsec":                                             dataSourceAlkiraConnectorIpsec(),
			"alkira_connector_ipsec_adv":                                         dataSourceAlkiraConnectorIpsecAdv(),
			"alkira_connector_oci_vcn":                                           dataSourceAlkiraConnectorOciVcn(),
			"alkira_connector_remote_access":                                     dataSourceAlkiraConnectorRemoteAccess(),
			"alkira_connector_vmware_sdwan":                                      dataSourceAlkiraConnectorVmwareSdwan(),
			"alkira_group":                                                       dataSourceAlkiraGroup(),
			"alkira_group_user":                                                  dataSourceAlkiraGroupUser(),
			"alkira_internet_application":                                        dataSourceAlkiraInternetApplication(),
			"alkira_ip_reservation":                                              dataSourceAlkiraIpReservation(),
			"alkira_list_as_path":                                                dataSourceAlkiraListAsPath(),
			"alkira_list_community":                                              dataSourceAlkiraListCommunity(),
			"alkira_list_extended_community":                                     dataSourceAlkiraListExtendedCommunity(),
			"alkira_list_global_cidr":                                            dataSourceAlkiraListGlobalCidr(),
			"alkira_list_udr":                                                    dataSourceAlkiraListUdr(),
			"alkira_peering_gateway_aws_tgw":                                     dataSourceAlkiraPeeringGatewayAwsTgw(),
			"alkira_peering_gateway_aws_tgw_attachment":                          dataSourceAlkiraPeeringGatewayAwsTgwAttachment(),
			"alkira_peering_gateway_azure_vnet_third_party_connector_attachment": dataSourceAlkiraPeeringGatewayAzureVnetThirdPartyConnectorAttachment(),
			"alkira_peering_gateway_cxp":                                         dataSourceAlkiraPeeringGatewayCxp(),
			"alkira_policy":                                                      dataSourceAlkiraPolicy(),
			"alkira_policy_nat_rule":                                             dataSourceAlkiraPolicyNatRule(),
			"alkira_policy_prefix_list":                                          dataSourceAlkiraPolicyPrefixList(),
			"alkira_policy_rule":                                                 dataSourceAlkiraPolicyRule(),
			"alkira_policy_rule_list":                                            dataSourceAlkiraPolicyRuleList(),
			"alkira_segment":                                                     dataSourceAlkiraSegment(),
			"alkira_zta_profile":                                                 dataSourceZtaProfile(),
		},
		ConfigureFunc: alkiraConfigure,
	}
}

func envDefaultFunc(k string) schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		if v := os.Getenv(k); v != "" {
			return v, nil
		}

		return nil, nil
	}
}

// boolEnvDefaultFunc resolves a boolean schema default from an environment
// variable, falling back to dv when the variable is unset. When set, the value
// is parsed with strconv.ParseBool so the variable can both enable ("true",
// "1") and disable ("false", "0") the attribute.
func boolEnvDefaultFunc(k string, dv bool) schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		v := os.Getenv(k)
		if v == "" {
			return dv, nil
		}

		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("invalid boolean value %q for %s: %w", v, k, err)
		}

		return parsed, nil
	}
}

func alkiraConfigure(d *schema.ResourceData) (interface{}, error) {
	alkiraClient, err := alkira.NewAlkiraClient(
		d.Get("portal").(string),
		d.Get("username").(string),
		d.Get("password").(string),
		d.Get("api_key").(string),
		d.Get("provision").(bool),
		d.Get("validation").(bool),
		d.Get("serialization_enabled").(bool),
		d.Get("serialization_timeout").(int),
		"header",
	)
	if err != nil {
		log.Printf("[ERROR] failed to initialize alkira provider, please check your credential and portal URI.")
		return nil, err
	}

	return alkiraClient, nil
}
