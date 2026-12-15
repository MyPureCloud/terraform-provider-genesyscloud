package webdeployments_configuration

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	knowledgeKnowledgebase "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/knowledge_knowledgebase"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v205/platformclientv2"
)

type scCustomMessageConfig struct {
	defaultVal string
	varType    string
}

type scModuleSetting struct {
	varType                        string
	enabled                        bool
	compactTemplateActive          bool
	detailedTemplateActive         bool
	detailedTemplateSidebarEnabled bool
}

type scScreenConfig struct {
	varType        string
	moduleSettings []scModuleSetting
}

type scEnabledCategoryConfig struct {
	categoryId string
	imageUri   string
}

type heroStyleSettingConfig struct {
	bgColor   string
	textColor string
	imageUri  string
}

type globalStyleSettingConfig struct {
	bgColor           string
	primaryColor      string
	primaryColorDark  string
	primaryColorLight string
	textColor         string
	fontFamily        string
}

type scStyleSettingConfig struct {
	heroStyleSetting   heroStyleSettingConfig
	globalStyleSetting globalStyleSettingConfig
}

type scConfig struct {
	enabled           bool
	kbId              string
	customMessages    []scCustomMessageConfig
	routerType        string
	screens           []scScreenConfig
	enabledCategories []scEnabledCategoryConfig
	styleSetting      scStyleSettingConfig
	feedbackEnabled   bool
}

type authSettings struct {
	enabled             bool
	integrationId       string
	allowSessionUpgrade bool
}

type testIpFilter struct {
	ipAddress string
	name      string
}

func TestAccResourceWebDeploymentsConfiguration(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel            = "webdeploy-config-test"
		resourcePath             = ResourceType + "." + resourceLabel
		configName               = "tf-config-" + uuid.NewString()
		configDescription        = "Test Configuration description"
		updatedConfigDescription = configDescription + " Updated"
		languages1               = []string{"en-us", "ja"}
		defaultLang1             = "en-us"
		languages2               = []string{"es"}
		defaultLang2             = "es"
	)

	cleanupWebDeploymentsConfiguration(t, "Test Configuration ")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages1,
					defaultLang1,
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "description", configDescription),
					resource.TestMatchResourceAttr(resourcePath, "status", regexp.MustCompile("^(Pending|Active)$")),
					resource.TestCheckResourceAttrSet(resourcePath, "version"),
					resource.TestCheckResourceAttr(resourcePath, "languages.#", strconv.Itoa(len(languages1))),
					resource.TestCheckResourceAttr(resourcePath, "languages.0", languages1[0]),
					resource.TestCheckResourceAttr(resourcePath, "languages.1", languages1[1]),
					resource.TestCheckResourceAttr(resourcePath, "default_language", defaultLang1),
					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "support_center.#", "0"),
				),
			},
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					updatedConfigDescription,
					languages2,
					defaultLang2,
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "description", updatedConfigDescription),
					resource.TestMatchResourceAttr(resourcePath, "status", regexp.MustCompile("^(Pending|Active)$")),
					resource.TestCheckResourceAttrSet(resourcePath, "version"),
					resource.TestCheckResourceAttr(resourcePath, "languages.#", strconv.Itoa(len(languages2))),
					resource.TestCheckResourceAttr(resourcePath, "languages.0", languages2[0]),
					resource.TestCheckResourceAttr(resourcePath, "default_language", defaultLang2),
					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "support_center.#", "0"),
				),
			},
			{
				ResourceName:            resourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func TestAccResourceWebDeploymentsConfigurationComplex(t *testing.T) {
	t.Skip("Skipping: videoChat feature is not yet implemented in this environment")
	var (
		// Knowledge Base Settings
		kbResourceLabel1 = "test-kb-1"
		kbName1          = "Test-Terraform-Knowledge-Base" + uuid.NewString()
		kbDesc1          = "kb created for terraform test 1"
		kbCoreLang1      = "en-US"

		// Webdeployment configuration
		configName        = "Test Configuration " + util.RandString(8)
		configDescription = "Test Configuration description " + util.RandString(32)
		resourcePath      = "genesyscloud_webdeployments_configuration.complex"

		channels       = []string{strconv.Quote("Webmessaging")}
		channelsUpdate = []string{strconv.Quote("Webmessaging"), strconv.Quote("Voice")}

		videoChannels       = []string{strconv.Quote("Webmessaging")}
		videoChannelsUpdate = []string{strconv.Quote("Webmessaging"), strconv.Quote("Voice")}

		authenticationSettings1 = authSettings{
			enabled:             true,
			integrationId:       uuid.NewString(),
			allowSessionUpgrade: true,
		}

		authenticationSettings2 = authSettings{
			enabled:             false,
			integrationId:       authenticationSettings1.integrationId,
			allowSessionUpgrade: false,
		}
	)

	cleanupWebDeploymentsConfiguration(t, "Test Configuration ")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
					kbResourceLabel1,
					kbName1,
					kbDesc1,
					kbCoreLang1,
				) + complexConfigurationResource(
					configName,
					configDescription,
					"genesyscloud_knowledge_knowledgebase."+kbResourceLabel1+".id",
					generateWebDeploymentConfigCobrowseSettings(
						util.TrueValue,
						util.TrueValue,
						util.TrueValue,
						util.TrueValue,
						channels,
						[]string{strconv.Quote("selector-one")},
						[]string{strconv.Quote("selector-one")},
						generatePauseCriteria("/sensitive", "Includes"),
						generatePauseCriteria("/login", "Equals"),
					),
					generateVideoSettings(
						util.TrueValue,
						videoChannels,
						util.TrueValue,
						util.TrueValue,
						util.TrueValue,
						"BLUR",
						util.TrueValue,
						util.TrueValue,
						util.TrueValue,
					),
					generateAuthenticationSettings(authenticationSettings1),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "description", configDescription),
					resource.TestCheckResourceAttr(resourcePath, "headless_mode_enabled", util.TrueValue),
					resource.TestMatchResourceAttr(resourcePath, "status", regexp.MustCompile("^(Pending|Active)$")),
					resource.TestCheckResourceAttrSet(resourcePath, "version"),

					resource.TestCheckResourceAttr(resourcePath, "languages.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "languages.0", "en-us"),
					resource.TestCheckResourceAttr(resourcePath, "languages.1", "ja"),
					resource.TestCheckResourceAttr(resourcePath, "default_language", "en-us"),

					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.language", "en-us"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.#", "5"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.0.key", "MessengerHomeHeaderTitle"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.0.value", "My Messenger Home Header Title"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.1.key", "MessengerHomeHeaderSubTitle"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.1.value", "My Messenger Home Header SubTitle"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.2.key", "PushNotificationTitle"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.2.value", "New Message"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.3.key", "PushNotificationBody"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.3.value", "You have a new message"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.4.key", "MessengerLauncherButtonText"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.4.value", "Chat with us"),

					resource.TestCheckResourceAttr(resourcePath, "position.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "position.0.alignment", "Auto"),
					resource.TestCheckResourceAttr(resourcePath, "position.0.side_space", "10"),
					resource.TestCheckResourceAttr(resourcePath, "position.0.bottom_space", "20"),

					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.visibility", "OnDemand"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.display_type", "IconAndText"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.icon.0.url", "https://my-domain/images/launcher-icon.png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.home_screen.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.home_screen.0.logo_url", "https://my-domain/images/my-logo.png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.styles.0.primary_color", "#B0B0B0"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.enable_attachments", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.file_types.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.file_types.0", "image/png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.max_file_size_kb", "100"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.file_types.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.file_types.0", "image/jpeg"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.max_file_size_kb", "123"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.session_persistence_type", "AcrossSubdomains"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.rich_survey_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.show_agent_typing_indicator", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.show_user_typing_indicator", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.auto_start_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.markdown_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.conversation_clear_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.conversation_disconnect.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.conversation_disconnect.0.enabled", "true"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.conversation_disconnect.0.type", "Send"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.notifications.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.notifications.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.notifications.0.notification_content_type", "IncludeMessagesContent"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.humanize.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.humanize.0.enabled", "true"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.humanize.0.bot.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.humanize.0.bot.0.name", "Marvin"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.conversations.0.humanize.0.bot.0.avatar_url", "https://my-domain-example.net/images/marvin.png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.knowledge.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.apps.0.knowledge.0.enabled", "true"),
					resource.TestCheckResourceAttrPair(resourcePath, "messenger.0.apps.0.knowledge.0.knowledge_base_id", "genesyscloud_knowledge_knowledgebase."+kbResourceLabel1, "id"),

					resource.TestCheckResourceAttr(resourcePath, "cobrowse.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_agent_control", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_agent_navigation", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_draw", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.channels.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.channels.0", "Webmessaging"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.mask_selectors.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.mask_selectors.0", "selector-one"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.readonly_selectors.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.readonly_selectors.0", "selector-one"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.0.url_fragment", "/sensitive"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.0.condition", "Includes"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.1.url_fragment", "/login"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.1.condition", "Equals"),

					resource.TestCheckResourceAttr(resourcePath, "video.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.channels.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.channels.0", "Webmessaging"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_screen_share", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_microphone", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.background", "BLUR"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_screen_share", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_microphone", util.TrueValue),

					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.excluded_query_parameters.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.excluded_query_parameters.0", "excluded-one"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.pageview_config", "Auto"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.0.selector", "first-selector"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.0.event_name", "first-click-event-name"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.1.selector", "second-selector"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.1.event_name", "second-click-event-name"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.selector", "form-selector-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.form_name", "form-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.capture_data_on_form_abandon", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.capture_data_on_form_submit", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.selector", "form-selector-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.form_name", "form-3"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.capture_data_on_form_abandon", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.capture_data_on_form_submit", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.0.event_name", "idle-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.0.idle_after_seconds", "88"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.1.event_name", "idle-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.1.idle_after_seconds", "30"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.0.selector", "in-viewport-selector-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.0.event_name", "in-viewport-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.1.selector", "in-viewport-selector-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.1.event_name", "in-viewport-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.0.event_name", "scroll-depth-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.0.percentage", "33"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.1.event_name", "scroll-depth-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.1.percentage", "66"),

					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.enabled", strconv.FormatBool(authenticationSettings1.enabled)),
					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.integration_id", authenticationSettings1.integrationId),
					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.allow_session_upgrade", strconv.FormatBool(authenticationSettings1.allowSessionUpgrade)),
					func(s *terraform.State) error {
						time.Sleep(45 * time.Second) // Wait for 45 seconds for resources to get deleted properly
						return nil
					},
				),
			},
			{
				// Update cobrowse settings
				Config: knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
					kbResourceLabel1,
					kbName1,
					kbDesc1,
					kbCoreLang1,
				) + complexConfigurationResource(
					configName,
					configDescription,
					"genesyscloud_knowledge_knowledgebase."+kbResourceLabel1+".id",
					generateWebDeploymentConfigCobrowseSettings(
						util.FalseValue,
						util.FalseValue,
						util.FalseValue,
						util.FalseValue,
						channelsUpdate,
						[]string{strconv.Quote("selector-one"), strconv.Quote("selector-two")},
						[]string{strconv.Quote("selector-one"), strconv.Quote("selector-two")},
						generatePauseCriteria("/sensitive", "Includes"),
						generatePauseCriteria("/login", "Equals"),
					),
					generateVideoSettings(
						util.TrueValue,
						videoChannelsUpdate,
						util.TrueValue,
						util.FalseValue,
						util.TrueValue,
						"NONE",
						util.TrueValue,
						util.FalseValue,
						util.TrueValue,
					),
					generateAuthenticationSettings(authenticationSettings2),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "description", configDescription),
					resource.TestMatchResourceAttr(resourcePath, "status", regexp.MustCompile("^(Pending|Active)$")),
					resource.TestCheckResourceAttrSet(resourcePath, "version"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.visibility", "OnDemand"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.display_type", "IconAndText"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.launcher_button.0.icon.0.url", "https://my-domain/images/launcher-icon.png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.home_screen.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.home_screen.0.logo_url", "https://my-domain/images/my-logo.png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.styles.0.primary_color", "#B0B0B0"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.enable_attachments", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.file_types.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.file_types.0", "image/png"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.0.max_file_size_kb", "100"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.file_types.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.file_types.0", "image/jpeg"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.file_upload.0.mode.1.max_file_size_kb", "123"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.session_persistence_type", "AcrossSubdomains"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.rich_survey_enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.enabled", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_agent_control", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_agent_navigation", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.allow_draw", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.channels.#", "2"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.channels", "Webmessaging"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.channels", "Voice"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.mask_selectors.#", "2"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.mask_selectors", "selector-one"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.mask_selectors", "selector-two"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.readonly_selectors.#", "2"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.readonly_selectors", "selector-one"),
					util.ValidateStringInArray(resourcePath, "cobrowse.0.readonly_selectors", "selector-two"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.0.url_fragment", "/sensitive"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.0.condition", "Includes"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.1.url_fragment", "/login"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.0.pause_criteria.1.condition", "Equals"),

					resource.TestCheckResourceAttr(resourcePath, "video.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.channels.#", "2"),
					util.ValidateStringInArray(resourcePath, "video.0.channels", "Webmessaging"),
					util.ValidateStringInArray(resourcePath, "video.0.channels", "Voice"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_screen_share", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_microphone", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.background", "NONE"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_screen_share", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_microphone", util.TrueValue),

					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.excluded_query_parameters.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.excluded_query_parameters.0", "excluded-one"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.pageview_config", "Auto"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.0.selector", "first-selector"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.0.event_name", "first-click-event-name"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.1.selector", "second-selector"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.click_event.1.event_name", "second-click-event-name"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.selector", "form-selector-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.form_name", "form-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.capture_data_on_form_abandon", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.0.capture_data_on_form_submit", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.selector", "form-selector-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.form_name", "form-3"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.capture_data_on_form_abandon", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.form_track_event.1.capture_data_on_form_submit", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.0.event_name", "idle-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.0.idle_after_seconds", "88"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.1.event_name", "idle-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.idle_event.1.idle_after_seconds", "30"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.0.selector", "in-viewport-selector-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.0.event_name", "in-viewport-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.1.selector", "in-viewport-selector-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.in_viewport_event.1.event_name", "in-viewport-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.0.event_name", "scroll-depth-event-1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.0.percentage", "33"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.1.event_name", "scroll-depth-event-2"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.scroll_depth_event.1.percentage", "66"),

					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.enabled", strconv.FormatBool(authenticationSettings2.enabled)),
					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.integration_id", authenticationSettings2.integrationId),
					resource.TestCheckResourceAttr(resourcePath, "authentication_settings.0.allow_session_upgrade", strconv.FormatBool(authenticationSettings2.allowSessionUpgrade)),
				),
			},
			{
				// Step 3: Update video settings without channels to verify graceful handling of omitted channels
				Config: knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
					kbResourceLabel1,
					kbName1,
					kbDesc1,
					kbCoreLang1,
				) + complexConfigurationResource(
					configName,
					configDescription,
					"genesyscloud_knowledge_knowledgebase."+kbResourceLabel1+".id",
					generateWebDeploymentConfigCobrowseSettings(
						util.FalseValue,
						util.FalseValue,
						util.FalseValue,
						util.FalseValue,
						channelsUpdate,
						[]string{strconv.Quote("selector-one"), strconv.Quote("selector-two")},
						[]string{strconv.Quote("selector-one"), strconv.Quote("selector-two")},
						generatePauseCriteria("/sensitive", "Includes"),
						generatePauseCriteria("/login", "Equals"),
					),
					generateVideoSettingsWithoutChannels(
						util.TrueValue,
						util.TrueValue,
						util.FalseValue,
						util.TrueValue,
						"NONE",
						util.TrueValue,
						util.FalseValue,
						util.TrueValue,
					),
					generateAuthenticationSettings(authenticationSettings2),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "video.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_screen_share", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.allow_microphone", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.agent.0.background", "NONE"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_camera", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_screen_share", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.user.0.allow_microphone", util.TrueValue),
				),
			},
			{
				ResourceName:            resourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func TestAccResourceWebDeploymentsConfigurationSupportCenter(t *testing.T) {
	t.Parallel()

	var (
		// Knowledge Base Settings
		kbResourceLabel1 = "test-kb-1"
		kbName1          = "Test-Terraform-Knowledge-Base" + uuid.NewString()
		kbDesc1          = "kb created for terraform test 1"
		kbCoreLang1      = "en-US"

		kbResourceLabel2 = "test-kb-2"
		kbName2          = "Test-Terraform-Knowledge-Base" + uuid.NewString()
		kbDesc2          = "kb created for terraform test 2"
		kbCoreLang2      = "en-US"

		// Support center config
		resourceLabel     = "webdeploy-config-test"
		resourcePath      = ResourceType + "." + resourceLabel
		configName        = "tf-config-" + uuid.NewString()
		configDescription = "Test Configuration description. Support Center"
		languages         = []string{"en-us", "ja"}
		defaultLang       = "en-us"
		supportCenter1    = scConfig{
			enabled: true,
			kbId:    "genesyscloud_knowledge_knowledgebase." + kbResourceLabel1,

			customMessages: []scCustomMessageConfig{
				{
					defaultVal: "Welcome Message po",
					varType:    "Welcome",
				},
				{
					defaultVal: "Fallback Message po",
					varType:    "Fallback",
				},
			},

			routerType: "Hash",

			screens: []scScreenConfig{
				{
					varType: "Home",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
						{
							varType:                        "Categories",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
						{
							varType:                        "TopViewedArticles",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
					},
				},
				{
					varType: "Category",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
						{
							varType:                        "Categories",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
					},
				},
				{
					varType: "SearchResults",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
						{
							varType:                        "Results",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
					},
				},
				{
					varType: "Article",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
						{
							varType:                        "Article",
							enabled:                        true,
							compactTemplateActive:          true,
							detailedTemplateActive:         true,
							detailedTemplateSidebarEnabled: true,
						},
					},
				},
			},

			styleSetting: scStyleSettingConfig{
				heroStyleSetting: heroStyleSettingConfig{
					bgColor:   "#000000",
					textColor: "#FFFFFF",
					imageUri:  "https://hero.hero.com/hero.png",
				},

				globalStyleSetting: globalStyleSettingConfig{
					bgColor:           "#000000",
					primaryColor:      "#FFFFFF",
					primaryColorDark:  "#111111",
					primaryColorLight: "#EEEEEE",
					textColor:         "#222222",
					fontFamily:        "Arial",
				},
			},

			feedbackEnabled: true,
		}

		// updated attributes
		supportCenter2 = scConfig{
			enabled: true,
			kbId:    "genesyscloud_knowledge_knowledgebase." + kbResourceLabel2,

			customMessages: []scCustomMessageConfig{
				{
					defaultVal: "Welcome Message 2",
					varType:    "Welcome",
				},
				{
					defaultVal: "Fallback Message 2",
					varType:    "Fallback",
				},
			},

			routerType: "Browser",

			screens: []scScreenConfig{
				{
					varType: "Home",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
						{
							varType:                        "Categories",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
						{
							varType:                        "TopViewedArticles",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
					},
				},
				{
					varType: "Category",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
						{
							varType:                        "Categories",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
					},
				},
				{
					varType: "SearchResults",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
						{
							varType:                        "Results",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
					},
				},
				{
					varType: "Article",
					moduleSettings: []scModuleSetting{
						{
							varType:                        "Search",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
						{
							varType:                        "Article",
							enabled:                        false,
							compactTemplateActive:          false,
							detailedTemplateActive:         false,
							detailedTemplateSidebarEnabled: false,
						},
					},
				},
			},

			styleSetting: scStyleSettingConfig{
				heroStyleSetting: heroStyleSettingConfig{
					bgColor:   "#000001",
					textColor: "#FFFFFE",
					imageUri:  "https://hero.hero.com/hero2.png",
				},

				globalStyleSetting: globalStyleSettingConfig{
					bgColor:           "#000001",
					primaryColor:      "#FFFFFE",
					primaryColorDark:  "#111112",
					primaryColorLight: "#EEEEEF",
					textColor:         "#222223",
					fontFamily:        "Arial",
				},
			},

			feedbackEnabled: false,
		}
	)

	cleanupWebDeploymentsConfiguration(t, "Test Configuration ")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
					kbResourceLabel1,
					kbName1,
					kbDesc1,
					kbCoreLang1,
				) + generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateSupportCenterSettings(supportCenter1),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "description", configDescription),
					resource.TestMatchResourceAttr(resourcePath, "status", regexp.MustCompile("^(Pending|Active)$")),
					resource.TestCheckResourceAttrSet(resourcePath, "version"),
					resource.TestCheckResourceAttr(resourcePath, "languages.#", strconv.Itoa(len(languages))),
					resource.TestCheckResourceAttr(resourcePath, "languages.0", languages[0]),
					resource.TestCheckResourceAttr(resourcePath, "languages.1", languages[1]),
					resource.TestCheckResourceAttr(resourcePath, "default_language", defaultLang),
					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "cobrowse.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "support_center.#", "1"),

					resource.TestCheckResourceAttr(resourcePath, "support_center.0.enabled", strconv.FormatBool(supportCenter1.enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.knowledge_base_id", supportCenter1.kbId),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.#", strconv.Itoa(len(supportCenter1.customMessages))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.0.default_value", supportCenter1.customMessages[0].defaultVal),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.0.type", supportCenter1.customMessages[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.1.default_value", supportCenter1.customMessages[1].defaultVal),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.1.type", supportCenter1.customMessages[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.router_type", supportCenter1.routerType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.#", strconv.Itoa(len(supportCenter1.screens))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.type", supportCenter1.screens[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.#", strconv.Itoa(len(supportCenter1.screens[0].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.type", supportCenter1.screens[0].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.type", supportCenter1.screens[0].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.type", supportCenter1.screens[0].moduleSettings[2].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[2].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[2].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[2].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[0].moduleSettings[2].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.type", supportCenter1.screens[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.#", strconv.Itoa(len(supportCenter1.screens[1].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.type", supportCenter1.screens[1].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.enabled", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.type", supportCenter1.screens[1].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.enabled", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[1].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.type", supportCenter1.screens[2].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.#", strconv.Itoa(len(supportCenter1.screens[2].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.type", supportCenter1.screens[2].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.enabled", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.type", supportCenter1.screens[2].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.enabled", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[2].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.type", supportCenter1.screens[3].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.#", strconv.Itoa(len(supportCenter1.screens[3].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.type", supportCenter1.screens[3].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.enabled", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.type", supportCenter1.screens[3].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.enabled", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter1.screens[3].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.background_color", supportCenter1.styleSetting.heroStyleSetting.bgColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.text_color", supportCenter1.styleSetting.heroStyleSetting.textColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.image_uri", supportCenter1.styleSetting.heroStyleSetting.imageUri),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.background_color", supportCenter1.styleSetting.globalStyleSetting.bgColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color", supportCenter1.styleSetting.globalStyleSetting.primaryColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color_dark", supportCenter1.styleSetting.globalStyleSetting.primaryColorDark),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color_light", supportCenter1.styleSetting.globalStyleSetting.primaryColorLight),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.text_color", supportCenter1.styleSetting.globalStyleSetting.textColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.font_family", supportCenter1.styleSetting.globalStyleSetting.fontFamily),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.feedback_enabled", strconv.FormatBool(supportCenter1.feedbackEnabled)),
					func(s *terraform.State) error {
						time.Sleep(45 * time.Second) // Wait for 45 seconds for resources to get deleted properly
						return nil
					},
				),
			},
			{
				Config: knowledgeKnowledgebase.GenerateKnowledgeKnowledgebaseResource(
					kbResourceLabel2,
					kbName2,
					kbDesc2,
					kbCoreLang2,
				) + generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateSupportCenterSettings(supportCenter2),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.enabled", strconv.FormatBool(supportCenter2.enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.knowledge_base_id", supportCenter2.kbId),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.#", strconv.Itoa(len(supportCenter2.customMessages))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.0.default_value", supportCenter2.customMessages[0].defaultVal),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.0.type", supportCenter2.customMessages[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.1.default_value", supportCenter2.customMessages[1].defaultVal),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.custom_messages.1.type", supportCenter2.customMessages[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.router_type", supportCenter2.routerType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.#", strconv.Itoa(len(supportCenter2.screens))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.type", supportCenter2.screens[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.#", strconv.Itoa(len(supportCenter2.screens[0].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.type", supportCenter2.screens[0].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.type", supportCenter2.screens[0].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.type", supportCenter2.screens[0].moduleSettings[2].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[2].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[2].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[2].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.0.module_settings.2.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[0].moduleSettings[2].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.type", supportCenter2.screens[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.#", strconv.Itoa(len(supportCenter2.screens[1].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.type", supportCenter2.screens[1].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.enabled", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.type", supportCenter2.screens[1].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.enabled", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.1.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[1].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.type", supportCenter2.screens[2].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.#", strconv.Itoa(len(supportCenter2.screens[2].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.type", supportCenter2.screens[2].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.enabled", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.type", supportCenter2.screens[2].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.enabled", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.2.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[2].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.type", supportCenter2.screens[3].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.#", strconv.Itoa(len(supportCenter2.screens[3].moduleSettings))),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.type", supportCenter2.screens[3].moduleSettings[0].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.enabled", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[0].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[0].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[0].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.0.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[0].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.type", supportCenter2.screens[3].moduleSettings[1].varType),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.enabled", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[1].enabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.compact_category_module_template_active", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[1].compactTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.detailed_category_module_template.0.active", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[1].detailedTemplateActive)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.screens.3.module_settings.1.detailed_category_module_template.0.sidebar_enabled", strconv.FormatBool(supportCenter2.screens[3].moduleSettings[1].detailedTemplateSidebarEnabled)),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.background_color", supportCenter2.styleSetting.heroStyleSetting.bgColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.text_color", supportCenter2.styleSetting.heroStyleSetting.textColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.hero_style_setting.0.image_uri", supportCenter2.styleSetting.heroStyleSetting.imageUri),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.background_color", supportCenter2.styleSetting.globalStyleSetting.bgColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color", supportCenter2.styleSetting.globalStyleSetting.primaryColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color_dark", supportCenter2.styleSetting.globalStyleSetting.primaryColorDark),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.primary_color_light", supportCenter2.styleSetting.globalStyleSetting.primaryColorLight),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.text_color", supportCenter2.styleSetting.globalStyleSetting.textColor),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.style_setting.0.global_style_setting.0.font_family", supportCenter2.styleSetting.globalStyleSetting.fontFamily),
					resource.TestCheckResourceAttr(resourcePath, "support_center.0.feedback_enabled", strconv.FormatBool(supportCenter2.feedbackEnabled)),
					func(s *terraform.State) error {
						time.Sleep(45 * time.Second) // Wait for 45 seconds for resources to get deleted properly
						return nil
					},
				),
			},
			{
				ResourceName:            resourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func generateConfigurationResource(resourceLabel, configName, description string, languages []string, defaultLang string, nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_webdeployments_configuration" "%s" {
		name = "%s"
		description = "%s"
		languages        = %s
		default_language = "%s"
		%s
	}
	`,
		resourceLabel,
		configName,
		description,
		util.GenerateStringArrayEnquote(languages...),
		defaultLang,
		strings.Join(nestedBlocks, "\n"))
}

func basicConfigurationResource(name, description string) string {
	return fmt.Sprintf(`
	resource "genesyscloud_webdeployments_configuration" "basic" {
		name             = "%s"
		description      = "%s"
		languages        = [ "en-us", "ja" ]
		default_language = "en-us"
	}
	`, name, description)
}

func complexConfigurationResource(name, description, kbId string, nestedBlocks ...string) string {
	return fmt.Sprintf(`
	resource "genesyscloud_webdeployments_configuration" "complex" {
		name = "%s"
		description = "%s"
		languages = [ "en-us", "ja" ]
		default_language = "en-us"
		headless_mode_enabled = true
		custom_i18n_labels {
			language = "en-us"
			localized_labels {
				key = "MessengerHomeHeaderTitle"
				value = "My Messenger Home Header Title"
			}
			localized_labels {
				key = "MessengerHomeHeaderSubTitle"
				value = "My Messenger Home Header SubTitle"
			}
			localized_labels {
				key = "PushNotificationTitle"
				value = "New Message"
			}
			localized_labels {
				key = "PushNotificationBody"
				value = "You have a new message"
			}
			localized_labels {
				key = "MessengerLauncherButtonText"
				value = "Chat with us"
			}
		}
		position {
			alignment = "Auto"
			side_space = 10
			bottom_space = 20
		}
		messenger {
			enabled = true
			launcher_button {
				visibility = "OnDemand"
				display_type = "IconAndText"
				icon {
					url = "https://my-domain/images/launcher-icon.png"
				}
			}
			home_screen {
				enabled = true
				logo_url = "https://my-domain/images/my-logo.png"
			}
			styles {
				primary_color = "#B0B0B0"
			}
			file_upload {
				enable_attachments = true
				mode {
					file_types = [ "image/png" ]
					max_file_size_kb = 100
				}
				mode {
					file_types = [ "image/jpeg" ]
					max_file_size_kb = 123
				}
			}
			session_persistence_type = "AcrossSubdomains"
			rich_survey_enabled = true
			apps {
				conversations {
					enabled = true
					show_agent_typing_indicator = true
					show_user_typing_indicator = true
					auto_start_enabled = true
					markdown_enabled = true
					conversation_disconnect {
						enabled = true
						type = "Send"
					}
					conversation_clear_enabled = true
					notifications {
						enabled = true
						notification_content_type = "IncludeMessagesContent"
					}
					humanize {
						enabled = true
						bot {
							name = "Marvin"
							avatar_url = "https://my-domain-example.net/images/marvin.png"
						}
					}
				}
				knowledge {
					enabled = true
					knowledge_base_id = %s
				}
			}
		}
		journey_events {
			enabled = true
			excluded_query_parameters = [ "excluded-one" ]

			pageview_config = "Auto"

			click_event {
				selector = "first-selector"
				event_name = "first-click-event-name"
			}
			click_event {
				selector = "second-selector"
				event_name = "second-click-event-name"
			}

			form_track_event {
				selector = "form-selector-1"
				form_name = "form-1"
				capture_data_on_form_abandon = true
				capture_data_on_form_submit = false
			}

			form_track_event {
				selector = "form-selector-2"
				form_name = "form-3"
				capture_data_on_form_abandon = false
				capture_data_on_form_submit = true
			}

			idle_event {
				event_name = "idle-event-1"
				idle_after_seconds = 88
			}

			idle_event {
				event_name = "idle-event-2"
				idle_after_seconds = 30
			}

			in_viewport_event {
				selector = "in-viewport-selector-1"
				event_name = "in-viewport-event-1"
			}

			in_viewport_event {
				selector = "in-viewport-selector-2"
				event_name = "in-viewport-event-2"
			}

			scroll_depth_event {
				event_name = "scroll-depth-event-1"
				percentage = 33
			}

			scroll_depth_event {
				event_name = "scroll-depth-event-2"
				percentage = 66
			}
		}
		%s
	}
	`, name, description, kbId, strings.Join(nestedBlocks, "\n"))
}

func generateWebDeploymentConfigCobrowseSettings(cbEnabled, cbAllowAgentControl string, cbAllowAgentNavigation string, cbAllowDraw string, cbChannels []string, cbMaskSelectors []string, cbReadonlySelectors []string, pauseCriteriaBlocks ...string) string {

	return fmt.Sprintf(`
	cobrowse {
		enabled = %s
		allow_agent_control = %s
		allow_agent_navigation = %s
		allow_draw = %s
		channels = [ %s ]
		mask_selectors = [ %s ]
		readonly_selectors = [ %s ]
		%s
	}
`, cbEnabled, cbAllowAgentControl, cbAllowAgentNavigation, cbAllowDraw, strings.Join(cbChannels, ", "), strings.Join(cbMaskSelectors, ", "), strings.Join(cbReadonlySelectors, ", "), strings.Join(pauseCriteriaBlocks, "\n"))
}

func generatePauseCriteria(urlFragment, condition string) string {
	return fmt.Sprintf(`pause_criteria {
	url_fragment = "%s"
	condition = "%s"
}`, urlFragment, condition)
}

func generateVideoSettings(enabled string, channels []string, agentAllowCamera, agentAllowScreenShare, agentAllowMicrophone, agentBackground, userAllowCamera, userAllowScreenShare, userAllowMicrophone string) string {
	return fmt.Sprintf(`
	video {
		enabled = %s
		channels = [ %s ]
		agent {
			allow_camera = %s
			allow_screen_share = %s
			allow_microphone = %s
			background = "%s"
		}
		user {
			allow_camera = %s
			allow_screen_share = %s
			allow_microphone = %s
		}
	}
`, enabled, strings.Join(channels, ", "), agentAllowCamera, agentAllowScreenShare, agentAllowMicrophone, agentBackground, userAllowCamera, userAllowScreenShare, userAllowMicrophone)
}

func generateVideoSettingsWithoutChannels(enabled string, agentAllowCamera, agentAllowScreenShare, agentAllowMicrophone, agentBackground, userAllowCamera, userAllowScreenShare, userAllowMicrophone string) string {
	return fmt.Sprintf(`
	video {
		enabled = %s
		agent {
			allow_camera = %s
			allow_screen_share = %s
			allow_microphone = %s
			background = "%s"
		}
		user {
			allow_camera = %s
			allow_screen_share = %s
			allow_microphone = %s
		}
	}
`, enabled, agentAllowCamera, agentAllowScreenShare, agentAllowMicrophone, agentBackground, userAllowCamera, userAllowScreenShare, userAllowMicrophone)
}

func generateSupportCenterSettings(supportCenter scConfig) string {
	var customMessages []string
	for _, customMessage := range supportCenter.customMessages {
		customMessages = append(customMessages, fmt.Sprintf(`
		custom_messages {
			default_value = "%s"
			type = "%s"
		}
		`, customMessage.defaultVal, customMessage.varType))
	}

	var screens []string
	for _, screen := range supportCenter.screens {
		var moduleSettings []string
		for _, moduleSetting := range screen.moduleSettings {
			moduleSettings = append(moduleSettings, fmt.Sprintf(`
			module_settings {
				type = "%s"
				enabled = %s
				compact_category_module_template_active = %s
				detailed_category_module_template {
					active = %s
					sidebar_enabled = %s
				}
			}
			`, moduleSetting.varType,
				strconv.FormatBool(moduleSetting.enabled),
				strconv.FormatBool(moduleSetting.compactTemplateActive),
				strconv.FormatBool(moduleSetting.detailedTemplateActive),
				strconv.FormatBool(moduleSetting.detailedTemplateSidebarEnabled)),
			)
		}
		screens = append(screens, fmt.Sprintf(`
		screens {
			type = "%s"
			%s
		}
		`, screen.varType, strings.Join(moduleSettings, "\n")))
	}

	var enabledCategories []string
	for _, enabledCategory := range supportCenter.enabledCategories {
		enabledCategories = append(enabledCategories, fmt.Sprintf(`
		enabled_categories {
			category_id = "%s"
			image_uri = "%s"
		}
		`, enabledCategory.categoryId, enabledCategory.imageUri))
	}

	styleSetting := fmt.Sprintf(`
	style_setting {
		hero_style_setting {
			background_color = "%s"
			text_color = "%s"
			image_uri = "%s"
		}
		global_style_setting {
			background_color = "%s"
			primary_color = "%s"
			primary_color_dark = "%s"
			primary_color_light = "%s"
			text_color = "%s"
			font_family = "%s"
		}
	}
	`, supportCenter.styleSetting.heroStyleSetting.bgColor,
		supportCenter.styleSetting.heroStyleSetting.textColor,
		supportCenter.styleSetting.heroStyleSetting.imageUri,
		supportCenter.styleSetting.globalStyleSetting.bgColor,
		supportCenter.styleSetting.globalStyleSetting.primaryColor,
		supportCenter.styleSetting.globalStyleSetting.primaryColorDark,
		supportCenter.styleSetting.globalStyleSetting.primaryColorLight,
		supportCenter.styleSetting.globalStyleSetting.textColor,
		supportCenter.styleSetting.globalStyleSetting.fontFamily,
	)

	return fmt.Sprintf(`
	support_center {
		enabled = %s
		knowledge_base_id = "%s"
		router_type = "%s"
		%s
		%s
		%s
		%s
		feedback_enabled = %s
	}
	`, strconv.FormatBool(supportCenter.enabled),
		supportCenter.kbId,
		supportCenter.routerType,
		strings.Join(customMessages, "\n"),
		strings.Join(screens, "\n"),
		strings.Join(enabledCategories, "\n"),
		styleSetting,
		strconv.FormatBool(supportCenter.feedbackEnabled),
	)
}

func generateAuthenticationSettings(authSettings authSettings) string {
	return fmt.Sprintf(`
		authentication_settings {
    		enabled        = %s
    		integration_id = "%s"
			allow_session_upgrade = %s
  		}
	`, strconv.FormatBool(authSettings.enabled), authSettings.integrationId, strconv.FormatBool(authSettings.allowSessionUpgrade))
}

func generateTrackingSettingsBlock(shouldKeepUrlFragment bool, searchParams []string, excludedParams []string, ipFilters []testIpFilter) string {
	return fmt.Sprintf(`
	journey_events {
		enabled = true
		tracking_settings {
			should_keep_url_fragment = %t
			search_query_parameters = %s
			excluded_query_parameters = %s
			%s
		}
	}`,
		shouldKeepUrlFragment,
		util.GenerateStringArrayEnquote(searchParams...),
		util.GenerateStringArrayEnquote(excludedParams...),
		generateIpFiltersBlocks(ipFilters),
	)
}

func generateIpFiltersBlocks(ipFilters []testIpFilter) string {
	if len(ipFilters) == 0 {
		return ""
	}

	var blocks []string
	for _, filter := range ipFilters {
		blocks = append(blocks, fmt.Sprintf(`
			ip_filters {
				ip_address = "%s"
				name = "%s"
			}`, filter.ipAddress, filter.name))
	}
	return strings.Join(blocks, "")
}

func generateJourneyEventsBlock(enabled bool, pageviewConfig string, excludedParam string, searchParams []string, excludedParams []string) string {
	var searchParamsStr, excludedParamsStr string
	if len(searchParams) > 0 {
		searchParamsStr = fmt.Sprintf("search_query_parameters = %s", util.GenerateStringArrayEnquote(searchParams...))
	}
	if len(excludedParams) > 0 {
		excludedParamsStr = fmt.Sprintf("excluded_query_parameters = %s", util.GenerateStringArrayEnquote(excludedParams...))
	}
	if excludedParam != "" {
		excludedParamsStr = fmt.Sprintf("excluded_query_parameters = [\"%s\"]", excludedParam)
	}

	var pageviewStr string
	if pageviewConfig != "" {
		pageviewStr = fmt.Sprintf("pageview_config = \"%s\"", pageviewConfig)
	}

	return fmt.Sprintf(`
	journey_events {
		enabled = %t
		%s
		%s
		%s
	}`, enabled, pageviewStr, searchParamsStr, excludedParamsStr)
}

func TestAccResourceWebDeploymentsConfigurationTrackingSettings(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel        = "webdeploy-tracking-test"
		resourcePath         = ResourceType + "." + resourceLabel
		configName           = "tf-tracking-config-" + uuid.NewString()
		configDescription    = "Test Configuration with Tracking Settings"
		languages            = []string{"en-us"}
		defaultLang          = "en-us"
		searchParams         = []string{"q", "search"}
		excludedParams       = []string{"utm_source", "ref"}
		ipFilters            = []testIpFilter{{"192.168.1.1", "office-network"}, {"10.0.0.1", "vpn-network"}}
		searchParamsUpdate   = []string{"query"}
		excludedParamsUpdate = []string{"utm_campaign"}
		ipFiltersUpdate      = []testIpFilter{{"2001:db8::1", "ipv6-network"}}
	)

	cleanupWebDeploymentsConfiguration(t, "tf-tracking-config-")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			// Create with basic tracking settings
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateTrackingSettingsBlock(
						true,           // should_keep_url_fragment
						searchParams,   // search_query_parameters
						excludedParams, // excluded_query_parameters
						ipFilters,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.should_keep_url_fragment", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.#", strconv.Itoa(len(searchParams))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.0", searchParams[0]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.1", searchParams[1]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.#", strconv.Itoa(len(excludedParams))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.0", excludedParams[0]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.1", excludedParams[1]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.#", strconv.Itoa(len(ipFilters))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.0.ip_address", ipFilters[0].ipAddress),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.0.name", ipFilters[0].name),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.1.ip_address", ipFilters[1].ipAddress),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.1.name", ipFilters[1].name),
				),
			},
			// Update tracking settings
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateTrackingSettingsBlock(
						false,                // should_keep_url_fragment (changed)
						searchParamsUpdate,   // search_query_parameters (changed)
						excludedParamsUpdate, // excluded_query_parameters (changed)
						ipFiltersUpdate,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.should_keep_url_fragment", util.FalseValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.#", strconv.Itoa(len(searchParamsUpdate))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.0", searchParamsUpdate[0]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.#", strconv.Itoa(len(excludedParamsUpdate))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.0", excludedParamsUpdate[0]),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.#", strconv.Itoa(len(ipFiltersUpdate))),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.0.ip_address", ipFiltersUpdate[0].ipAddress),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.0.name", ipFiltersUpdate[0].name),
				),
			},
			// Test with minimal tracking settings (only boolean field)
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateTrackingSettingsBlock(
						true,             // should_keep_url_fragment
						[]string{},       // empty search_query_parameters
						[]string{},       // empty excluded_query_parameters
						[]testIpFilter{}, // empty ip_filters
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.should_keep_url_fragment", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.#", "0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.#", "0"),
				),
			},
			// Remove tracking settings (test without tracking_settings block)
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateJourneyEventsBlock(true, "", "", []string{}, []string{}), // journey_events without tracking_settings
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "journey_events.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.#", "0"),
				),
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func TestAccResourceWebDeploymentsConfigurationTrackingSettingsLimits(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel     = "webdeploy-limits-test"
		resourcePath      = ResourceType + "." + resourceLabel
		configName        = "tf-limits-config-" + uuid.NewString()
		configDescription = "Test Configuration with Maximum Limits"
		languages         = []string{"en-us"}
		defaultLang       = "en-us"
	)

	// Generate maximum allowed parameters (50 each)
	maxSearchParams := make([]string, 50)
	maxExcludedParams := make([]string, 50)
	for i := 0; i < 50; i++ {
		maxSearchParams[i] = fmt.Sprintf("search_param_%d", i)
		maxExcludedParams[i] = fmt.Sprintf("excluded_param_%d", i)
	}

	// Generate maximum allowed IP filters (10)
	maxIpFilters := make([]testIpFilter, 10)
	for i := 0; i < 10; i++ {
		maxIpFilters[i] = testIpFilter{
			ipAddress: fmt.Sprintf("192.168.1.%d", i+1),
			name:      fmt.Sprintf("host_%d", i+1),
		}
	}

	cleanupWebDeploymentsConfiguration(t, "tf-limits-config-")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateTrackingSettingsBlock(
						true,
						maxSearchParams,
						maxExcludedParams,
						maxIpFilters,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.#", "50"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.excluded_query_parameters.#", "50"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.#", "10"),
					// Test first and last elements
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.0", "search_param_0"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.search_query_parameters.49", "search_param_49"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.0.ip_address", "192.168.1.1"),
					resource.TestCheckResourceAttr(resourcePath, "journey_events.0.tracking_settings.0.ip_filters.9.ip_address", "192.168.1.10"),
				),
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func TestAccResourceWebDeploymentsConfigurationVideoRecording(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel     = "webdeploy-video-recording-test"
		resourcePath      = ResourceType + "." + resourceLabel
		configName        = "tf-video-recording-config-" + uuid.NewString()
		configDescription = "Test Configuration with video recording consent"
		languages         = []string{"en-us"}
		defaultLang       = "en-us"
		disclaimer        = "This video session may be recorded."
		disclaimerUpdate  = "This video session will be recorded."
		acceptance        = "I consent to this video session being recorded."
	)

	cleanupWebDeploymentsConfiguration(t, "tf-video-recording-config-")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			// Create with recording required
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateVideoRecordingConsentLabels(defaultLang, disclaimer, acceptance),
					generateVideoRecordingSettings("true", "Required"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "video.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.enabled", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.allowed", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.consent_mode", "Required"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.language", defaultLang),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.#", "2"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.0.key", "VideoRecordingConsentDisclaimer"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.0.value", disclaimer),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.1.key", "VideoRecordingConsentAcceptance"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.1.value", acceptance),
				),
			},
			// Update consent mode and disclaimer text
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateVideoRecordingConsentLabels(defaultLang, disclaimerUpdate, acceptance),
					generateVideoRecordingSettings("true", "Optional"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.allowed", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.consent_mode", "Optional"),
					resource.TestCheckResourceAttr(resourcePath, "custom_i18n_labels.0.localized_labels.0.value", disclaimerUpdate),
				),
			},
			// Update consent mode to None
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateVideoRecordingConsentLabels(defaultLang, disclaimerUpdate, acceptance),
					generateVideoRecordingSettings("true", "None"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.allowed", util.TrueValue),
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.consent_mode", "None"),
				),
			},
			// Disable recording
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateVideoRecordingConsentLabels(defaultLang, disclaimerUpdate, acceptance),
					generateVideoRecordingSettings("false", "None"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "video.0.recording.0.allowed", util.FalseValue),
				),
			},
			{
				ResourceName:            resourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

func TestAccResourceWebDeploymentsConfigurationVideoRecordingInvalid(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel = "webdeploy-video-recording-invalid"
		configName    = "tf-video-recording-config-" + uuid.NewString()
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					"invalid consent mode",
					[]string{"en-us"},
					"en-us",
					generateVideoRecordingSettings("true", "Foo"),
				),
				ExpectError: regexp.MustCompile(`consent_mode to be one of`),
			},
		},
	})
}

func TestAccResourceWebDeploymentsConfigurationRichSurvey(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel     = "webdeploy-rich-survey-test"
		resourcePath      = ResourceType + "." + resourceLabel
		configName        = "tf-rich-survey-config-" + uuid.NewString()
		configDescription = "Test Configuration with rich survey"
		languages         = []string{"en-us"}
		defaultLang       = "en-us"
	)

	cleanupWebDeploymentsConfiguration(t, "tf-rich-survey-config-")

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			// Create without rich_survey_enabled (backward compatible)
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateRichSurveyMessengerSettings(""),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "name", configName),
					resource.TestCheckResourceAttr(resourcePath, "messenger.#", "1"),
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.enabled", util.TrueValue),
					// An unset nested bool is sent as false, so the API should return false
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.rich_survey_enabled", util.FalseValue),
				),
			},
			// Explicitly disable rich surveys
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateRichSurveyMessengerSettings(util.FalseValue),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.rich_survey_enabled", util.FalseValue),
				),
			},
			// Update to enable rich surveys
			{
				Config: generateConfigurationResource(
					resourceLabel,
					configName,
					configDescription,
					languages,
					defaultLang,
					generateRichSurveyMessengerSettings(util.TrueValue),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePath, "messenger.0.rich_survey_enabled", util.TrueValue),
				),
			},
			{
				ResourceName:            resourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
		CheckDestroy: verifyConfigurationDestroyed,
	})
}

// generateRichSurveyMessengerSettings renders a messenger block. An empty richSurveyEnabled omits the attribute.
func generateRichSurveyMessengerSettings(richSurveyEnabled string) string {
	richSurveyAttr := ""
	if richSurveyEnabled != "" {
		richSurveyAttr = "rich_survey_enabled = " + richSurveyEnabled
	}
	return fmt.Sprintf(`
	messenger {
		enabled = true
		%s
	}
`, richSurveyAttr)
}

func generateVideoRecordingConsentLabels(language, disclaimer, acceptance string) string {
	return fmt.Sprintf(`
	custom_i18n_labels {
		language = "%s"
		localized_labels {
			key   = "VideoRecordingConsentDisclaimer"
			value = "%s"
		}
		localized_labels {
			key   = "VideoRecordingConsentAcceptance"
			value = "%s"
		}
	}
`, language, disclaimer, acceptance)
}

func generateVideoRecordingSettings(allowed, consentMode string) string {
	return fmt.Sprintf(`
	video {
		enabled  = true
		channels = ["Webmessaging"]
		recording {
			allowed      = %s
			consent_mode = "%s"
		}
	}
`, allowed, consentMode)
}

func verifyConfigurationDestroyed(state *terraform.State) error {
	api := platformclientv2.NewWebDeploymentsApi()

	for _, rs := range state.RootModule().Resources {
		if rs.Type != "genesyscloud_webdeployments_configuration" {
			continue
		}

		_, response, err := api.GetWebdeploymentsConfigurationVersionsDraft(rs.Primary.ID)

		if util.IsStatus404(response) {
			continue
		}

		if err != nil {
			return fmt.Errorf("Unexpected error while checking that configuration has been destroyed: %s", err)
		}

		return fmt.Errorf("Configuration %s still exists when it was expected to have been destroyed", rs.Primary.ID)
	}

	return nil
}

func cleanupWebDeploymentsConfiguration(t *testing.T, prefix string) {
	config, err := provider.AuthorizeSdk()
	if err != nil {
		t.Logf("Failed to authorize SDK: %s", err)
		return
	}
	deploymentsAPI := platformclientv2.NewWebDeploymentsApiWithConfig(config)

	configurations, resp, getErr := deploymentsAPI.GetWebdeploymentsConfigurations("", "", "", false)
	if getErr != nil {
		t.Logf("failed to get page of configurations: %v %v", getErr, resp)
		return
	}

	for _, configuration := range *configurations.Entities {
		if configuration.Name != nil && strings.HasPrefix(*configuration.Name, prefix) {
			resp, delErr := deploymentsAPI.DeleteWebdeploymentsConfiguration(*configuration.Id)
			if delErr != nil {
				t.Logf("Failed to delete configuration %s: %s %v", *configuration.Id, delErr, resp)
			}
			time.Sleep(5 * time.Second)
		}
	}
}
