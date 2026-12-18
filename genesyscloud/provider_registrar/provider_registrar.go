package provider_registrar

import (
	"sync"

	integrationApple "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_apple"
	integrationAppleIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_apple_identity_resolution"
	cMessagingWhatsapp "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_whatsapp"
	integrationWhatsappIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_whatsapp_identity_resolution"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	gcloud "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud"
	accessPolicy "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/access_policy"
	agenticVirtualAgent "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/agentic_virtual_agent"
	agenticVirtualAgentVersion "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/agentic_virtual_agent_version"
	agenticVirtualAgentVersionPublish "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/agentic_virtual_agent_version_publish"
	aiStudioSummarySetting "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/ai_studio_summary_setting"
	analyticsDataretentionSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/analytics_dataretention_settings"
	dt "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_datatable"
	dtr "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_datatable_row"
	emergencyGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_emergencygroup"
	flow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	grammar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_grammar"
	grammarLanguage "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_grammar_language"
	archIvr "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_ivr"
	architectIvrIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_ivr_identity_resolution"
	architectSchedulegroups "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_schedulegroups"
	architectSchedules "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_schedules"
	userPrompt "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_user_prompt"
	authDivision "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/auth_division"
	authRole "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/auth_role"
	authorizatioProduct "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/authorization_product"
	authorizationRolesSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/authorization_roles_settings"
	bcpTfExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/bcp_tf_exporter"
	businessRulesDecisionTable "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/business_rules_decision_table"
	businessRulesSchema "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/business_rules_schema"
	caseManagementCaseplan "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/case_management_caseplan"
	integrationInstagram "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_instagram"
	integrationInstagramIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_instagram_identity_resolution"
	cMessagingOpen "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_open"
	cMessagingOpenIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_integrations_open_identity_resolution"
	cMessageSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_settings"
	cMessageSettingsDefault "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_settings_default"
	supportedContent "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_supportedcontent"
	cmSupportedContentDefault "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_messaging_supportedcontent_default"
	conversationsSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/conversations_settings"
	employeeperformanceExternalmetricsDefinition "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/employeeperformance_externalmetrics_definitions"
	externalContacts "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/external_contacts"
	externalSource "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/external_contacts_external_source"
	externalOrganization "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/external_contacts_organization"
	externalUser "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/external_user"
	flowLogLevel "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/flow_loglevel"
	flowMilestone "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/flow_milestone"
	flowOutcome "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/flow_outcome"
	greeting "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/greeting"
	greetingUser "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/greeting_user"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group"
	groupGreeting "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group_greeting"
	groupRoles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group_roles"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/guide"
	guideVersion "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/guide_version"
	idpAdfs "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_adfs"
	idpGeneric "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_generic"
	idpGsuite "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_gsuite"
	idpOkta "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_okta"
	idpOneLogin "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_onelogin"
	idpPing "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_ping"
	idpPurecloud "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_purecloud"
	idpSalesforce "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/idp_salesforce"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration"
	integrationAction "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_action"
	integrationActionDraft "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_action_draft"
	integrationConfig "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_config"
	integrationCred "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_credential"
	integrationCustomAuth "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_custom_auth_action"
	integrationFacebook "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/integration_facebook"
	intentsCategories "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/intents_categories"
	intentsCustomerintents "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/intents_customerintents"
	journeyActionMap "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_action_map"
	journeyActionTemplate "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_action_template"
	journeyOutcomePredictor "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_outcome_predictor"
	journeySegment "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_segment"
	journeyViewSchedule "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_view_schedule"
	journeyViews "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/journey_views"
	knowledgeCategory "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_category"
	knowledgeDocument "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_document"
	knowledgeDocumentVariation "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_document_variation"
	knowledgeKnowledgebase "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_knowledgebase"
	knowledgeLabel "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_label"
	learningModules "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/learning_modules"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/location"
	oauth "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/oauth_client"
	oAuthSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/organization_authentication_settings"
	oPresenceDefinition "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/organization_presence_definition"
	oAuthPairing "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/orgauthorization_pairing"
	obAttemptLimit "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_attempt_limit"
	obCallableTimeset "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_callabletimeset"
	obCallResponseSet "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_callanalysisresponseset"
	obCampaign "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_campaign"
	obCampaignRule "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_campaignrule"
	obContactList "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_contact_list"
	outboundContactListContact "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_contact_list_contact"
	obContactListTemplate "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_contact_list_template"
	obContactListFilter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_contactlistfilter"
	obDigitalRuleSet "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_digitalruleset"
	obDncList "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_dnclist"
	obfst "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_filespecificationtemplate"
	obMessagingCampaign "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_messagingcampaign"
	obs "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_ruleset"
	obSequence "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_sequence"
	obSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_settings"
	obwm "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/outbound_wrapupcode_mappings"
	pat "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/process_automation_trigger"
	qualityFormsEvaluation "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/quality_forms_evaluation"
	qualityFormsSurvey "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/quality_forms_survey"
	qualityMiner "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/quality_miner"
	recMediaRetPolicy "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/recording_media_retention_policy"
	recordingSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/recording_settings"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
	respmanagementLibrary "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/responsemanagement_library"
	responsemanagementResponse "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/responsemanagement_response"
	responsemanagementResponseasset "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/responsemanagement_responseasset"
	routingEmailDomain "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_email_domain"
	routingEmailRoute "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_email_route"
	routingEmailRouteIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_email_route_identity_resolution"
	routingLanguage "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_language"
	routingQueue "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_queue"
	routingQueueConditionalGroupActivation "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_queue_conditional_group_activation"
	routingQueueConditionalGroupRouting "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_queue_conditional_group_routing"
	routingQueueIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_queue_identity_resolution"
	routingQueueOutboundEmailAddress "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_queue_outbound_email_address"
	routingSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_settings"
	routingSkill "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill"
	routingSkillGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill_group"
	smsAddresses "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_sms_addresses"
	routingUtilization "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_utilization"
	routingUtilizationLabel "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_utilization_label"
	routingWrapupcode "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_wrapupcode"
	screenMonitoringSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/screen_monitoring_settings"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/scripts"
	sttCategory "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_category"
	dictionaryFeedback "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_dictionaryfeedback"
	sttProgram "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_program"
	sentimentFeedback "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_sentimentfeedback"
	sttSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_settings"
	sttTopic "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/speechandtextanalytics_topic"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/station"
	workbin "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_workbin"
	workitem "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_workitem"
	workitemSchema "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_workitem_schema"
	worktype "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype"
	workitemDateBasedRule "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype_flow_datebased_rule"
	workitemOnAttributeChangeRule "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype_flow_onattributechange_rule"
	workitemOnCreateRule "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype_flow_oncreate_rule"
	worktypeStatus "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype_status"
	worktypeStatusTransition "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/task_management_worktype_status_transition"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/team"
	did "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_did"
	didPool "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_did_pool"
	edgeGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_edge_group"
	extPool "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_extension_pool"
	lineBaseSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_linebasesettings"
	edgePhone "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_phone"
	phoneBaseSettings "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_phonebasesettings"
	edgeSite "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_site"
	siteOutboundRoutes "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_site_outbound_route"
	edgesTrunk "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_trunk"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_trunkbasesettings"
	tfexp "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/tfexporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/user"
	userRoles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/user_roles"
	usersRules "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/users_rules"
	webDeployConfig "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/webdeployments_configuration"
	webDeployDeploy "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/webdeployments_deployment"
	webDeployIdentityResolution "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/webdeployments_deployment_identity_resolution"
	workforcemanagementBusinessunits "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/workforcemanagement_businessunits"
	buActivityCode "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/workforcemanagement_businessunits_activitycode"
)

/*
Package provider_registrar handles the registration and management of Terraform provider resources,
data sources, and resource exporters for the Genesys Cloud provider.

Key Components:

1. Package-level variables:
   - providerResources: Maps resource names to schema.Resource definitions
   - providerDataSources: Maps data source names to schema.Resource definitions
   - resourceExporters: Maps resource names to ResourceExporter definitions

2. RegisterInstance struct:
   Thread-safe structure that manages resource registration using mutex locks:
   - resourceMapMutex: Controls access to provider resources
   - datasourceMapMutex: Controls access to data sources
   - exporterMapMutex: Controls access to resource exporters

3. Main Functions:
   - GetProviderResources(): Returns registered resources and data sources
   - resourceMapsAreRegistered(): Validates if resources are properly registered
   - registerResources(): Initializes and registers all Genesys Cloud resources

Each resource is registered using the SetRegistrar method with a RegisterInstance.

Note: The package resource_register cannot take on this responsibility without incurring
circular dependency issues with the package tf_exporter
*/

var (
	providerResources     = make(map[string]*schema.Resource)
	providerResourceTypes = make([]string, 0)
	providerDataSources   = make(map[string]*schema.Resource)
	resourceExporters     = make(map[string]*resourceExporter.ResourceExporter)
)

type RegisterInstance struct {
	resourceMapMutex   sync.RWMutex
	datasourceMapMutex sync.RWMutex
	exporterMapMutex   sync.RWMutex
}

func GetProviderResources() (resources map[string]*schema.Resource, datasources map[string]*schema.Resource) {
	if !resourceMapsAreRegistered() {
		registerResources()
	}
	return providerResources, providerDataSources
}

func GetResourceExporters() (exporters map[string]*resourceExporter.ResourceExporter) {
	if !resourceMapsAreRegistered() {
		registerResources()
	}
	return resourceExporters
}

// GetResourceExporterByResourceType returns the resource exporter for a given resource type
// Needed by MRMO - do not remove if it appears to be unused
func GetResourceExporterByResourceType(resourceType string) *resourceExporter.ResourceExporter {
	if !resourceMapsAreRegistered() {
		registerResources()
	}
	return resourceExporters[resourceType]
}

// GetClonedResourceExporterByResourceType returns a per-call copy of the registry exporter
// so MRMO export does not mutate shared singleton state.
func GetClonedResourceExporterByResourceType(resourceType string) *resourceExporter.ResourceExporter {
	return resourceExporter.CloneResourceExporter(GetResourceExporterByResourceType(resourceType))
}

// ResourceTypeSupportsExport reports whether the provider has a ResourceExporter for the
// given type (required for MRMO ExportByType and bulk export paths).
func ResourceTypeSupportsExport(resourceType string) bool {
	return GetResourceExporterByResourceType(resourceType) != nil
}

func GetResourceTypeNames() []string {
	if !resourceMapsAreRegistered() {
		registerResources()
	}
	return providerResourceTypes
}

func resourceMapsAreRegistered() bool {
	if providerResources == nil || providerDataSources == nil || resourceExporters == nil {
		return false
	}
	if len(providerResources) == 0 || len(providerDataSources) == 0 || len(resourceExporters) == 0 {
		return false
	}
	return true
}

func registerResources() {
	regInstance := &RegisterInstance{}
	aiStudioSummarySetting.SetRegistrar(regInstance)                       //Registering aiStudioSummarySetting
	agenticVirtualAgent.SetRegistrar(regInstance)                          //Registering agentic virtual agent
	agenticVirtualAgentVersion.SetRegistrar(regInstance)                   //Registering agentic virtual agent version
	agenticVirtualAgentVersionPublish.SetRegistrar(regInstance)            //Registering agentic virtual agent version publish
	authRole.SetRegistrar(regInstance)                                     //Registering auth_role
	authDivision.SetRegistrar(regInstance)                                 //Registering auth_division
	oauth.SetRegistrar(regInstance)                                        //Registering oauth_client
	dt.SetRegistrar(regInstance)                                           //Registering architect data table
	dtr.SetRegistrar(regInstance)                                          //Registering architect data table row
	emergencyGroup.SetRegistrar(regInstance)                               //Registering architect emergency group
	architectSchedulegroups.SetRegistrar(regInstance)                      //Registering architect schedule groups
	architectSchedules.SetRegistrar(regInstance)                           //Registering architect schedules
	dictionaryFeedback.SetRegistrar(regInstance)                           //Registering dictionary feedback
	sentimentFeedback.SetRegistrar(regInstance)                            //Registering sentiment feedback
	sttSettings.SetRegistrar(regInstance)                                  //Registering speech and text analytics settings
	sttTopic.SetRegistrar(regInstance)                                     //Registering speech and text analytics topics
	sttCategory.SetRegistrar(regInstance)                                  //Registering speech and text analytics categories
	sttProgram.SetRegistrar(regInstance)                                   //Registering speech and text analytics programs
	employeeperformanceExternalmetricsDefinition.SetRegistrar(regInstance) //Registering employee performance external metrics definitions
	grammar.SetRegistrar(regInstance)                                      //Registering architect grammar
	grammarLanguage.SetRegistrar(regInstance)                              //Registering architect grammar language
	groupGreeting.SetRegistrar(regInstance)                                //Registering group greeting
	greeting.SetRegistrar(regInstance)                                     //Registering greeting
	greetingUser.SetRegistrar(regInstance)                                 //Registering greeting user
	groupRoles.SetRegistrar(regInstance)                                   //Registering group roles
	guide.SetRegistrar(regInstance)                                        //Registering guide
	guideVersion.SetRegistrar(regInstance)                                 //Registering Guide Version
	edgePhone.SetRegistrar(regInstance)                                    //Registering telephony  providers edges phone
	edgeSite.SetRegistrar(regInstance)                                     //Registering telephony providers edges site
	siteOutboundRoutes.SetRegistrar(regInstance)                           //Registering telephony providers edges site outbound routes
	flow.SetRegistrar(regInstance)                                         //Registering architect flow
	flowLogLevel.SetRegistrar(regInstance)                                 //Registering flow log Level
	flowMilestone.SetRegistrar(regInstance)                                //Registering flow milestone
	flowOutcome.SetRegistrar(regInstance)                                  //Registering flow outcome
	station.SetRegistrar(regInstance)                                      //Registering station
	pat.SetRegistrar(regInstance)                                          //Registering process automation triggers
	obs.SetRegistrar(regInstance)                                          //Resistering outbound ruleset
	obMessagingCampaign.SetRegistrar(regInstance)                          //Registering outbound messaging campaign
	obwm.SetRegistrar(regInstance)                                         //Registering outbound wrapup code mappings
	oAuthSettings.SetRegistrar(regInstance)                                //Registering organization authentication settings
	oPresenceDefinition.SetRegistrar(regInstance)                          //Registering organization presence definition
	gcloud.SetRegistrar(regInstance)                                       //Registering genesyscloud
	obAttemptLimit.SetRegistrar(regInstance)                               //Registering outbound attempt limit
	obCallableTimeset.SetRegistrar(regInstance)                            //Registering outbound callable timeset
	obCallResponseSet.SetRegistrar(regInstance)                            //Registering outbound call analysis response set
	obCampaign.SetRegistrar(regInstance)                                   //Registering outbound campaign
	obCampaignRule.SetRegistrar(regInstance)                               //Registering outbound campaignrule
	obContactList.SetRegistrar(regInstance)                                //Registering outbound contact list
	obContactListFilter.SetRegistrar(regInstance)                          //Registering outbound contact list filter
	obContactListTemplate.SetRegistrar(regInstance)                        //Registering outbound contact list template
	obSequence.SetRegistrar(regInstance)                                   //Registering outbound sequence
	obSettings.SetRegistrar(regInstance)                                   //Registering outbound settings
	obfst.SetRegistrar(regInstance)                                        //Registering outbound file specification template
	obDncList.SetRegistrar(regInstance)                                    //Registering outbound dnclist
	obDigitalRuleSet.SetRegistrar(regInstance)                             //Registering outbound digital ruleset
	oAuthPairing.SetRegistrar(regInstance)                                 //Registering orgauthorization pairing
	scripts.SetRegistrar(regInstance)                                      //Registering Scripts
	smsAddresses.SetRegistrar(regInstance)                                 //Registering routing sms addresses
	idpAdfs.SetRegistrar(regInstance)                                      //Registering idp adfs
	idpSalesforce.SetRegistrar(regInstance)                                //Registering idp salesforce
	idpOkta.SetRegistrar(regInstance)                                      //Registering idp okta
	idpOneLogin.SetRegistrar(regInstance)                                  //Registering idp onelogin
	idpGeneric.SetRegistrar(regInstance)                                   //Registering idp generic
	idpPing.SetRegistrar(regInstance)                                      //Registering idp ping
	idpPurecloud.SetRegistrar(regInstance)                                 //Registering idp purecloud
	idpGsuite.SetRegistrar(regInstance)                                    //Registering idp gsuite
	integration.SetRegistrar(regInstance)                                  //Registering integrations
	integrationCustomAuth.SetRegistrar(regInstance)                        //Registering integrations custom auth actions
	integrationAction.SetRegistrar(regInstance)                            //Registering integrations actions
	integrationActionDraft.SetRegistrar(regInstance)                       //Registering integrations action draft
	integrationCred.SetRegistrar(regInstance)                              //Registering integrations credentials
	integrationConfig.SetRegistrar(regInstance)                            //Registering integrations config (standalone)
	integrationFacebook.SetRegistrar(regInstance)                          //Registering integrations Facebook
	integrationInstagram.SetRegistrar(regInstance)                         //Registering integrations Instagram
	integrationInstagramIdentityResolution.SetRegistrar(regInstance)       //Registering integrations Instagram identity resolution
	integrationApple.SetRegistrar(regInstance)                             //Registering conversations messaging integrations apple
	integrationAppleIdentityResolution.SetRegistrar(regInstance)           //Registering conversations messaging integrations apple identity resolution
	intentsCustomerintents.SetRegistrar(regInstance)                       //Registering customer intent
	intentsCategories.SetRegistrar(regInstance)                            //Registering intent category
	caseManagementCaseplan.SetRegistrar(regInstance)                       //Registering case management caseplan
	recMediaRetPolicy.SetRegistrar(regInstance)                            //Registering recording media retention policies
	recordingSettings.SetRegistrar(regInstance)                            //Registering recording settings
	analyticsDataretentionSettings.SetRegistrar(regInstance)               //Registering analytics data retention settings
	screenMonitoringSettings.SetRegistrar(regInstance)                     //Registering screen monitoring settings
	responsemanagementResponse.SetRegistrar(regInstance)                   //Registering responsemanagement responses
	responsemanagementResponseasset.SetRegistrar(regInstance)              //Registering responsemanagement response asset
	respmanagementLibrary.SetRegistrar(regInstance)                        //Registering responsemanagement library
	routingEmailRoute.SetRegistrar(regInstance)                            //Registering routing email route
	routingEmailRouteIdentityResolution.SetRegistrar(regInstance)          //Registering routing email route identity resolution
	did.SetRegistrar(regInstance)                                          //Registering telephony did
	didPool.SetRegistrar(regInstance)                                      //Registering telephony did pools
	archIvr.SetRegistrar(regInstance)                                      //Registering architect ivr
	architectIvrIdentityResolution.SetRegistrar(regInstance)               //Registering architect ivr identity resolution
	workbin.SetRegistrar(regInstance)                                      //Registering task management workbin
	workitemSchema.SetRegistrar(regInstance)                               //Registering task management workitem schema
	worktype.SetRegistrar(regInstance)                                     //Registering task management worktype
	worktypeStatus.SetRegistrar(regInstance)                               //Registering task management worktype status
	worktypeStatusTransition.SetRegistrar(regInstance)                     //Registering task management worktype status Transition
	workitem.SetRegistrar(regInstance)                                     //Registering task management workitem
	workitemOnCreateRule.SetRegistrar(regInstance)                         //Registering task management oncreate rule
	workitemOnAttributeChangeRule.SetRegistrar(regInstance)                //Registering task management onattributechange rule
	buActivityCode.SetRegistrar(regInstance)                               //Registering workforce management business unit activity code
	workitemDateBasedRule.SetRegistrar(regInstance)                        //Registering task management datebased rule
	externalContacts.SetRegistrar(regInstance)                             //Registering external contacts
	externalUser.SetRegistrar(regInstance)                                 //Registering external user identity
	team.SetRegistrar(regInstance)                                         //Registering team
	telephony_providers_edges_trunkbasesettings.SetRegistrar(regInstance)  //Registering telephony_providers_edges_trunkbasesettings package
	edgeGroup.SetRegistrar(regInstance)                                    //Registering edges edge group
	webDeployConfig.SetRegistrar(regInstance)                              //Registering webdeployments_config
	webDeployDeploy.SetRegistrar(regInstance)                              //Registering webdeployments_deploy
	webDeployIdentityResolution.SetRegistrar(regInstance)                  //Registering webdeployments identity resolution
	authorizatioProduct.SetRegistrar(regInstance)                          //Registering Authorization Product
	accessPolicy.SetRegistrar(regInstance)                                 //Registering Access Policy
	authorizationRolesSettings.SetRegistrar(regInstance)                   //Registering Authorization Roles Settings
	extPool.SetRegistrar(regInstance)                                      //Registering Extension Pool
	phoneBaseSettings.SetRegistrar(regInstance)                            //Registering Phone Base Settings
	lineBaseSettings.SetRegistrar(regInstance)                             //Registering Line Base Settings
	edgesTrunk.SetRegistrar(regInstance)                                   //Registering Edges Trunk Settings
	resourceExporter.SetRegisterExporter(resourceExporters)                //Registering register exporters
	userRoles.SetRegistrar(regInstance)                                    //Registering user roles
	user.SetRegistrar(regInstance)                                         //Registering user
	journeyOutcomePredictor.SetRegistrar(regInstance)                      //Registering journey outcome predictor
	journeyActionTemplate.SetRegistrar(regInstance)                        //Registering journey action template
	group.SetRegistrar(regInstance)                                        //Registering group
	userPrompt.SetRegistrar(regInstance)                                   //Registering user prompt
	routingQueue.SetRegistrar(regInstance)                                 //Registering routing queue
	routingQueueConditionalGroupActivation.SetRegistrar(regInstance)       //Registering routing queue conditional group activation
	routingQueueConditionalGroupRouting.SetRegistrar(regInstance)          //Registering routing queue conditional group routing
	routingQueueIdentityResolution.SetRegistrar(regInstance)               //Registering routing queue identity resolution
	routingQueueOutboundEmailAddress.SetRegistrar(regInstance)             //Registering routing queue outbound email address
	outboundContactListContact.SetRegistrar(regInstance)                   //Registering outbound contact list contact
	routingSettings.SetRegistrar(regInstance)                              //Registering routing Settings
	routingUtilization.SetRegistrar(regInstance)                           //Registering routing utilization
	routingUtilizationLabel.SetRegistrar(regInstance)                      //Registering routing utilization label
	journeyViews.SetRegistrar(regInstance)                                 //Registering journey views
	journeyViewSchedule.SetRegistrar(regInstance)                          //Registering journey view schedule
	journeySegment.SetRegistrar(regInstance)                               //Registering journey Segment
	journeyActionMap.SetRegistrar(regInstance)                             //Registering journey Action Map
	routingWrapupcode.SetRegistrar(regInstance)                            //Registering routing wrapupcode
	routingLanguage.SetRegistrar(regInstance)                              //Registering Routing Language
	routingEmailDomain.SetRegistrar(regInstance)                           //Registering Routing Email Domain
	supportedContent.SetRegistrar(regInstance)                             //Registering Supported Content
	routingSkill.SetRegistrar(regInstance)                                 //Registering Routing Skill
	cMessageSettings.SetRegistrar(regInstance)                             //Registering conversations messaging settings
	conversationsSettings.SetRegistrar(regInstance)                        //Registering conversations settings
	routingSkillGroup.SetRegistrar(regInstance)                            //Registering routing skill group
	cMessageSettingsDefault.SetRegistrar(regInstance)                      //Registering conversations messaging settings default
	cmSupportedContentDefault.SetRegistrar(regInstance)                    //Registering conversations supported content default
	cMessagingOpen.SetRegistrar(regInstance)                               //Registering conversations messaging open
	cMessagingOpenIdentityResolution.SetRegistrar(regInstance)             //Registering conversations messaging open identity resolution
	cMessagingWhatsapp.SetRegistrar(regInstance)                           //Registering conversations messaging whatsapp
	integrationWhatsappIdentityResolution.SetRegistrar(regInstance)        //Registering conversations messaging integrations whatsapp identity resolution
	location.SetRegistrar(regInstance)                                     //Registering location
	knowledgeDocument.SetRegistrar(regInstance)                            //Registering knowledge document
	knowledgeDocumentVariation.SetRegistrar(regInstance)                   //Registering knowledge document variation
	externalOrganization.SetRegistrar(regInstance)                         //Registering external organization
	externalSource.SetRegistrar(regInstance)                               //Registering external source
	knowledgeCategory.SetRegistrar(regInstance)                            //Registering knowledge category
	knowledgeLabel.SetRegistrar(regInstance)                               //Registering Knowledge Label
	knowledgeKnowledgebase.SetRegistrar(regInstance)                       //Registering Knowledge base
	qualityFormsEvaluation.SetRegistrar(regInstance)                       //Registering quality forms evaluation
	qualityFormsSurvey.SetRegistrar(regInstance)                           //Registering quality forms survey
	qualityMiner.SetRegistrar(regInstance)                                 //Registering quality miner
	businessRulesSchema.SetRegistrar(regInstance)                          //Registering business rules schema
	businessRulesDecisionTable.SetRegistrar(regInstance)                   //Registering business rules decision table
	workforcemanagementBusinessunits.SetRegistrar(regInstance)             //Registering workforcemanagement businessunits
	learningModules.SetRegistrar(regInstance)                              //Registering learning modules
	usersRules.SetRegistrar(regInstance)                                   //Registering users rules
	// setting resources for Use cases  like TF export where provider is used in resource classes.
	tfexp.SetRegistrar(regInstance)         //Registering tf exporter
	bcpTfExporter.SetRegistrar(regInstance) //Registering bcp tf exporter
	registrar.SetResources(providerResources, providerDataSources)
}

func (r *RegisterInstance) RegisterResource(resourceType string, resource *schema.Resource) {
	r.resourceMapMutex.Lock()
	defer r.resourceMapMutex.Unlock()

	// Wrap CRUD methods to automatically inject resource type into context
	// This allows SDK debug logs to include resource type without requiring
	// each resource file to manually call SetResourceContext
	provider.WrapResourceWithType(resourceType, resource)

	providerResources[resourceType] = resource
	providerResourceTypes = append(providerResourceTypes, resourceType)
}

func (r *RegisterInstance) RegisterDataSource(dataSourceType string, datasource *schema.Resource) {
	r.datasourceMapMutex.Lock()
	defer r.datasourceMapMutex.Unlock()

	// Wrap ReadContext to automatically inject data source type into context
	// This allows SDK debug logs to include data source type without requiring
	// each data source file to manually call SetResourceContext
	provider.WrapResourceWithType(dataSourceType, datasource)

	providerDataSources[dataSourceType] = datasource
}

func (r *RegisterInstance) RegisterExporter(exporterName string, resourceExporter *resourceExporter.ResourceExporter) {
	r.exporterMapMutex.Lock()
	defer r.exporterMapMutex.Unlock()
	resourceExporters[exporterName] = resourceExporter
}
