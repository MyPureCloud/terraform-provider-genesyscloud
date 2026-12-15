---
page_title: "genesyscloud_webdeployments_configuration Resource - terraform-provider-genesyscloud"
subcategory: ""
description: |-
  Genesys Cloud Web Deployment Configuration
---
# genesyscloud_webdeployments_configuration (Resource)

<!-- This document is automatically generated. Do not edit manually. Make changes to the schema, examples, or apis.md files in examples/resources/ and run 'make docs' to regenerate. -->

Genesys Cloud Web Deployment Configuration

## API Usage

The following Genesys Cloud APIs are used by this resource. Ensure your OAuth Client has been granted the necessary scopes and permissions to perform these operations:

* [GET /api/v2/webdeployments/configurations](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-webdeployments-configurations)
* [POST /api/v2/webdeployments/configurations](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-webdeployments-configurations)
* [DELETE /api/v2/webdeployments/configurations/{configurationId}](https://developer.genesys.cloud/devapps/api-explorer#delete-api-v2-webdeployments-configurations--configurationId-)
* [GET /api/v2/webdeployments/configurations/{configurationId}/versions](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-webdeployments-configurations--configurationId--versions)
* [GET /api/v2/webdeployments/configurations/{configurationId}/versions/draft](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-webdeployments-configurations--configurationId--versions-draft)
* [PUT /api/v2/webdeployments/configurations/{configurationId}/versions/draft](https://developer.genesys.cloud/devapps/api-explorer#put-api-v2-webdeployments-configurations--configurationId--versions-draft)
* [POST /api/v2/webdeployments/configurations/{configurationId}/versions/draft/publish](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-webdeployments-configurations--configurationId--versions-draft-publish)
* [GET /api/v2/webdeployments/configurations/{configurationId}/versions/{versionId}](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-webdeployments-configurations--configurationId--versions--versionId-)

## Permissions and Scopes

The following permissions are required to use this resource:

* `webDeployments:configuration:add`
* `webDeployments:configuration:delete`
* `webDeployments:configuration:edit`
* `webDeployments:configuration:view`

The following OAuth scopes are required to use this resource:

* `webdeployments`
* `webdeployments:readonly`


## Example Usage

```terraform
resource "genesyscloud_webdeployments_configuration" "example_configuration" {
  name                  = "Example Web Deployment Configuration"
  description           = "This example configuration shows how to define a full web deployment configuration"
  languages             = ["en-us", "ja"]
  default_language      = "en-us"
  headless_mode_enabled = true
  custom_i18n_labels {
    language = "en-us"
    localized_labels {
      key   = "MessengerHomeHeaderTitle"
      value = "Custom Header Title"
    }
    localized_labels {
      key   = "MessengerHomeHeaderSubTitle"
      value = "Custom Header Subtitle"
    }
    localized_labels {
      key   = "MessengerLauncherButtonText"
      value = "Chat with us"
    }
    localized_labels {
      key   = "VideoRecordingConsentDisclaimer"
      value = "This video session may be recorded."
    }
    localized_labels {
      key   = "VideoRecordingConsentAcceptance"
      value = "I consent to this video session being recorded."
    }
  }
  position {
    alignment    = "Auto"
    side_space   = 10
    bottom_space = 20
  }
  messenger {
    enabled = true
    launcher_button {
      visibility   = "OnDemand"
      display_type = "IconAndText"
      icon {
        url = "https://my-domain/images/launcher-icon.png"
      }
    }
    home_screen {
      enabled  = true
      logo_url = "https://my-domain/images/my-logo.png"
    }
    styles {
      primary_color = "#B0B0B0"
    }
    file_upload {
      mode {
        file_types       = ["image/png"]
        max_file_size_kb = 256
      }
      mode {
        file_types       = ["image/jpeg"]
        max_file_size_kb = 128
      }
    }
    rich_survey_enabled = true
    apps {
      conversations {
        enabled                     = true
        show_agent_typing_indicator = true
        show_user_typing_indicator  = true
        auto_start_enabled          = true
        markdown_enabled            = true
        conversation_disconnect {
          enabled = true
          type    = "Send"
        }
        conversation_clear_enabled = true
        humanize {
          enabled = true
          bot {
            name       = "Marvin"
            avatar_url = "https://my-domain-example.net/images/marvin.png"
          }
        }
      }
      knowledge {
        enabled           = true
        knowledge_base_id = genesyscloud_knowledge_knowledgebase.example_knowledgebase.id
      }
    }
  }
  cobrowse {
    enabled                = true
    allow_agent_control    = true
    allow_agent_navigation = true
    allow_draw             = true
    channels               = ["Webmessaging", "Voice"]
    mask_selectors         = [".my-class", "#my-id"]
    readonly_selectors     = [".my-class", "#my-id"]
    pause_criteria {
      url_fragment = "/sensitive"
      condition    = "Includes"
    }
  }
  video {
    enabled  = true
    channels = ["Webmessaging", "Voice"]
    agent {
      allow_camera       = true
      allow_screen_share = true
      allow_microphone   = true
      background         = "BLUR"
      background_image {
        url = "https://my-domain/images/background.png"
      }
    }
    user {
      allow_camera       = true
      allow_screen_share = true
      allow_microphone   = true
    }
    recording {
      allowed      = true
      consent_mode = "Required"
    }
  }
  # journey_events {
  #   enabled                   = true
  #   excluded_query_parameters = ["marketingCampaign"]

  #   pageview_config = "Auto"
  #   tracking_settings {
  #     should_keep_url_fragment   = true
  #     search_query_parameters    = ["q", "search", "term"]
  #     excluded_query_parameters  = ["utm_source", "utm_medium"]
  #     ip_filters {
  #       ip_address = "192.168.1.1"
  #       name       = "office-network"
  #     }
  #     ip_filters {
  #       ip_address = "2001:db8::1"
  #       name       = "ipv6-network"
  #     }
  #   }

  #   click_event {
  #     selector   = ".promo-button"
  #     event_name = "promo:interest"
  #   }
  #   click_event {
  #     selector   = ".cancel-button"
  #     event_name = "service:cancel"
  #   }

  #   form_track_event {
  #     selector                     = ".interest-submit"
  #     form_name                    = "interest"
  #     capture_data_on_form_abandon = true
  #     capture_data_on_form_submit  = false
  #   }

  #   form_track_event {
  #     selector                     = ".feedback-submit"
  #     form_name                    = "feedback"
  #     capture_data_on_form_abandon = false
  #     capture_data_on_form_submit  = true
  #   }

  #   idle_event {
  #     event_name         = "idle:short"
  #     idle_after_seconds = 30
  #   }

  #   idle_event {
  #     event_name         = "idle:long"
  #     idle_after_seconds = 120
  #   }

  #   in_viewport_event {
  #     selector   = ".promo-banner"
  #     event_name = "promo:visible"
  #   }

  #   in_viewport_event {
  #     selector   = ".call-to-action"
  #     event_name = "action:encouraged"
  #   }

  #   scroll_depth_event {
  #     event_name = "scroll:half"
  #     percentage = 50
  #   }

  #   scroll_depth_event {
  #     event_name = "scroll:footer"
  #     percentage = 90
  #   }
  # }
  authentication_settings {
    enabled               = true
    integration_id        = genesyscloud_integration.example_embedded_client_integration.id
    allow_session_upgrade = true
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `default_language` (String) The default language to use for the configuration.
- `languages` (List of String) A list of languages supported on the configuration.
- `name` (String) Deployment name

### Optional

- `authentication_settings` (Block List, Max: 1) Settings for authenticated webdeployments. (see [below for nested schema](#nestedblock--authentication_settings))
- `cobrowse` (Block List, Max: 1) Settings concerning cobrowse (see [below for nested schema](#nestedblock--cobrowse))
- `custom_i18n_labels` (Block List) The localization settings for homescreen app (see [below for nested schema](#nestedblock--custom_i18n_labels))
- `description` (String) Deployment description
- `headless_mode_enabled` (Boolean) Headless Mode Support which Controls UI components. When enabled, native UI components will be disabled and allows for custom-built UI.
- `journey_events` (Block List, Max: 1) Settings concerning journey events (see [below for nested schema](#nestedblock--journey_events))
- `messenger` (Block List, Max: 1) Settings concerning messenger (see [below for nested schema](#nestedblock--messenger))
- `position` (Block List, Max: 1) Settings concerning position (see [below for nested schema](#nestedblock--position))
- `status` (String) The current status of the deployment. Valid values: Pending, Active, Inactive, Error, Deleting.
- `support_center` (Block List, Max: 1) Settings concerning knowledge portal (previously support center) (see [below for nested schema](#nestedblock--support_center))
- `video` (Block List, Max: 1) Settings concerning video chat (see [below for nested schema](#nestedblock--video))

### Read-Only

- `id` (String) The ID of this resource.
- `version` (String) The version of the configuration.

<a id="nestedblock--authentication_settings"></a>
### Nested Schema for `authentication_settings`

Required:

- `enabled` (Boolean) Indicate if these auth is required for this deployment. If, for example, this flag is set to true then webmessaging sessions can not send messages unless the end-user is authenticated.
- `integration_id` (String) The integration identifier which contains the auth settings required on the deployment.

Optional:

- `allow_session_upgrade` (Boolean) Allow end-users to upgrade an anonymous session to authenticated conversation.


<a id="nestedblock--cobrowse"></a>
### Nested Schema for `cobrowse`

Optional:

- `allow_agent_control` (Boolean) Whether agent can take control over customer's screen or not
- `allow_agent_navigation` (Boolean) Whether agent can use navigation feature over customer's screen or not
- `allow_draw` (Boolean) Whether drawing is enabled or not
- `channels` (List of String) List of channels through which cobrowse is available (for now only Webmessaging and Voice)
- `enabled` (Boolean) Whether or not cobrowse is enabled
- `mask_selectors` (List of String) List of CSS selectors which should be masked when screen sharing is active
- `pause_criteria` (Block List) Pause criteria that will pause cobrowse if some of them are met in the user's URL (see [below for nested schema](#nestedblock--cobrowse--pause_criteria))
- `readonly_selectors` (List of String) List of CSS selectors which should be read-only when screen sharing is active

<a id="nestedblock--cobrowse--pause_criteria"></a>
### Nested Schema for `cobrowse.pause_criteria`

Required:

- `condition` (String) The condition to be applied to the `url_fragment`. Conditions are 'includes', 'does_not_include', 'starts_with', 'ends_with', 'equals'
- `url_fragment` (String) A string representing a part of the URL that, when matched according to the specified condition, will trigger a pause in the cobrowse session



<a id="nestedblock--custom_i18n_labels"></a>
### Nested Schema for `custom_i18n_labels`

Optional:

- `language` (String) Language of localized labels in messenger homescreen, push notification, messenger launcher button, or video recording consent (eg. en-us, de-de)
- `localized_labels` (Block List) Contains localized labels used in messenger homescreen, push notification, messenger launcher button, or video recording consent. PushNotificationTitle and PushNotificationBody are required when notifications are enabled. (see [below for nested schema](#nestedblock--custom_i18n_labels--localized_labels))

<a id="nestedblock--custom_i18n_labels--localized_labels"></a>
### Nested Schema for `custom_i18n_labels.localized_labels`

Required:

- `key` (String) Contains localized label key used in messenger homescreen, push notification, messenger launcher button, or video recording consent. VideoRecordingConsentDisclaimer and VideoRecordingConsentAcceptance are the consent texts shown to the customer when video recording is allowed.
- `value` (String) Contains localized label value used in messenger homescreen, push notification, messenger launcher button, or video recording consent.



<a id="nestedblock--journey_events"></a>
### Nested Schema for `journey_events`

Optional:

- `click_event` (Block List) Details about a selector event trigger (see [below for nested schema](#nestedblock--journey_events--click_event))
- `enabled` (Boolean) Whether or not journey event collection is enabled Defaults to `true`.
- `excluded_query_parameters` (List of String, Deprecated) *DEPRECATED: This field has no effect and will be removed in a later version.* List of parameters to be excluded from the query string
- `form_track_event` (Block List) Details about a forms tracking event trigger (see [below for nested schema](#nestedblock--journey_events--form_track_event))
- `idle_event` (Block List) Details about an idle event trigger (see [below for nested schema](#nestedblock--journey_events--idle_event))
- `in_viewport_event` (Block List) Details about a selector event trigger (see [below for nested schema](#nestedblock--journey_events--in_viewport_event))
- `pageview_config` (String) Controls how the pageview events are tracked.Valid values: Auto, Once, Off
- `scroll_depth_event` (Block List) Details about a scroll percentage event trigger (see [below for nested schema](#nestedblock--journey_events--scroll_depth_event))
- `search_query_parameters` (List of String, Deprecated) *DEPRECATED: This field has no effect and will be removed in a later version.* List of query parameters used for search (e.g. 'q')
- `should_keep_url_fragment` (Boolean, Deprecated) *DEPRECATED: This field has no effect and will be removed in a later version.* Whether or not to keep the URL fragment
- `tracking_settings` (Block List, Max: 1) Configuration settings for tracking behavior and filtering (see [below for nested schema](#nestedblock--journey_events--tracking_settings))

<a id="nestedblock--journey_events--click_event"></a>
### Nested Schema for `journey_events.click_event`

Required:

- `event_name` (String) Name of event triggered when element matching selector is interacted with
- `selector` (String) Element that triggers event


<a id="nestedblock--journey_events--form_track_event"></a>
### Nested Schema for `journey_events.form_track_event`

Required:

- `capture_data_on_form_abandon` (Boolean) Whether to capture the form data in the form abandoned event
- `capture_data_on_form_submit` (Boolean) Whether to capture the form data in the form submitted event
- `form_name` (String) Prefix for the form submitted or abandoned event name
- `selector` (String) Form element that triggers the form submitted or abandoned event


<a id="nestedblock--journey_events--idle_event"></a>
### Nested Schema for `journey_events.idle_event`

Required:

- `event_name` (String) Name of event triggered after period of inactivity

Optional:

- `idle_after_seconds` (Number) Number of seconds of inactivity before an event is triggered


<a id="nestedblock--journey_events--in_viewport_event"></a>
### Nested Schema for `journey_events.in_viewport_event`

Required:

- `event_name` (String) Name of event triggered when element matching selector is interacted with
- `selector` (String) Element that triggers event


<a id="nestedblock--journey_events--scroll_depth_event"></a>
### Nested Schema for `journey_events.scroll_depth_event`

Required:

- `event_name` (String) Name of event triggered after scrolling to the specified percentage
- `percentage` (Number) Percentage of a webpage at which an event is triggered


<a id="nestedblock--journey_events--tracking_settings"></a>
### Nested Schema for `journey_events.tracking_settings`

Optional:

- `excluded_query_parameters` (List of String) List of parameters to be excluded from the query string
- `ip_filters` (Block List, Max: 10) IP address filtering configuration for tracking restrictions (see [below for nested schema](#nestedblock--journey_events--tracking_settings--ip_filters))
- `search_query_parameters` (List of String) List of query parameters used for search e.g. 'query'
- `should_keep_url_fragment` (Boolean) Whether to keep the URL fragment & it defaults to `false` Defaults to `false`.

<a id="nestedblock--journey_events--tracking_settings--ip_filters"></a>
### Nested Schema for `journey_events.tracking_settings.ip_filters`

Required:

- `ip_address` (String) IP address or CIDR range to filter e.g. '192.168.1.0/24'
- `name` (String) Descriptive name for the IP address filter




<a id="nestedblock--messenger"></a>
### Nested Schema for `messenger`

Optional:

- `apps` (Block List, Max: 1) The apps embedded in the messenger (see [below for nested schema](#nestedblock--messenger--apps))
- `enabled` (Boolean) Whether or not messenger is enabled
- `file_upload` (Block List, Max: 1) File upload settings for messenger (see [below for nested schema](#nestedblock--messenger--file_upload))
- `home_screen` (Block List, Max: 1) The settings for the home screen (see [below for nested schema](#nestedblock--messenger--home_screen))
- `launcher_button` (Block List, Max: 1) The settings for the launcher button (see [below for nested schema](#nestedblock--messenger--launcher_button))
- `rich_survey_enabled` (Boolean) Whether or not rich in-app surveys are enabled for messenger
- `session_persistence_type` (String) The session persistence type for messenger. Valid values: AcrossSubdomains, DomainOrSubdomainOnly
- `styles` (Block List, Max: 1) The style settings for messenger (see [below for nested schema](#nestedblock--messenger--styles))

<a id="nestedblock--messenger--apps"></a>
### Nested Schema for `messenger.apps`

Optional:

- `conversations` (Block List, Max: 1) Conversation settings that handles chats within the messenger (see [below for nested schema](#nestedblock--messenger--apps--conversations))
- `knowledge` (Block List, Max: 1) The knowledge base config for messenger (see [below for nested schema](#nestedblock--messenger--apps--knowledge))

<a id="nestedblock--messenger--apps--conversations"></a>
### Nested Schema for `messenger.apps.conversations`

Optional:

- `auto_start_enabled` (Boolean) The auto start for the messenger conversation
- `conversation_clear_enabled` (Boolean) The conversation clear settings for the messenger app
- `conversation_disconnect` (Block List, Max: 1) The conversation disconnect for the messenger app (see [below for nested schema](#nestedblock--messenger--apps--conversations--conversation_disconnect))
- `enabled` (Boolean) The toggle to enable or disable conversations
- `humanize` (Block List, Max: 1) The humanize conversations settings for the messenger app (see [below for nested schema](#nestedblock--messenger--apps--conversations--humanize))
- `markdown_enabled` (Boolean) The markdown for the messenger app
- `notifications` (Block List, Max: 1) The notification settings for messenger conversations (see [below for nested schema](#nestedblock--messenger--apps--conversations--notifications))
- `session_duration_seconds` (Number) The guest session duration in seconds for messenger conversations
- `show_agent_typing_indicator` (Boolean) The toggle to enable or disable typing indicator for messenger
- `show_user_typing_indicator` (Boolean) The toggle to enable or disable typing indicator for messenger

<a id="nestedblock--messenger--apps--conversations--conversation_disconnect"></a>
### Nested Schema for `messenger.apps.conversations.conversation_disconnect`

Optional:

- `enabled` (Boolean) whether or not conversation disconnect setting is enabled
- `type` (String) Conversation disconnect type


<a id="nestedblock--messenger--apps--conversations--humanize"></a>
### Nested Schema for `messenger.apps.conversations.humanize`

Optional:

- `bot` (Block List, Max: 1) Bot messenger profile setting (see [below for nested schema](#nestedblock--messenger--apps--conversations--humanize--bot))
- `enabled` (Boolean) Whether or not humanize conversations setting is enabled

<a id="nestedblock--messenger--apps--conversations--humanize--bot"></a>
### Nested Schema for `messenger.apps.conversations.humanize.bot`

Optional:

- `avatar_url` (String) The avatar URL of the bot
- `name` (String) The name of the bot



<a id="nestedblock--messenger--apps--conversations--notifications"></a>
### Nested Schema for `messenger.apps.conversations.notifications`

Optional:

- `enabled` (Boolean) Whether or not notifications are enabled
- `notification_content_type` (String) The notification content type. Valid values: IncludeMessagesContent, ExcludeMessagesContent



<a id="nestedblock--messenger--apps--knowledge"></a>
### Nested Schema for `messenger.apps.knowledge`

Optional:

- `enabled` (Boolean) whether or not knowledge base is enabled
- `knowledge_base_id` (String) The knowledge base for messenger



<a id="nestedblock--messenger--file_upload"></a>
### Nested Schema for `messenger.file_upload`

Optional:

- `enable_attachments` (Boolean) Whether or not file attachments are enabled
- `mode` (Block List) The list of supported file upload modes (see [below for nested schema](#nestedblock--messenger--file_upload--mode))

<a id="nestedblock--messenger--file_upload--mode"></a>
### Nested Schema for `messenger.file_upload.mode`

Optional:

- `file_types` (List of String) A list of supported content types for uploading files.Valid values: image/jpeg, image/gif, image/png
- `max_file_size_kb` (Number) The maximum file size for file uploads in kilobytes. Default is 10240 (10 MB)



<a id="nestedblock--messenger--home_screen"></a>
### Nested Schema for `messenger.home_screen`

Optional:

- `enabled` (Boolean) Whether or not home screen is enabled
- `logo_url` (String) URL for custom logo to appear in home screen


<a id="nestedblock--messenger--launcher_button"></a>
### Nested Schema for `messenger.launcher_button`

Optional:

- `display_type` (String) The display type for the launcher button. Valid values: Icon, Text, IconAndText
- `icon` (Block List, Max: 1) Icon settings for the launcher button (see [below for nested schema](#nestedblock--messenger--launcher_button--icon))
- `visibility` (String) The visibility settings for the button.Valid values: On, Off, OnDemand

<a id="nestedblock--messenger--launcher_button--icon"></a>
### Nested Schema for `messenger.launcher_button.icon`

Optional:

- `url` (String) URL for the custom launcher icon



<a id="nestedblock--messenger--styles"></a>
### Nested Schema for `messenger.styles`

Optional:

- `primary_color` (String) The primary color of messenger in hexadecimal



<a id="nestedblock--position"></a>
### Nested Schema for `position`

Optional:

- `alignment` (String) The alignment for position
- `bottom_space` (Number) The bottomspace value for position
- `side_space` (Number) The sidespace value for position


<a id="nestedblock--support_center"></a>
### Nested Schema for `support_center`

Required:

- `enabled` (Boolean) Whether or not knowledge portal (previously support center) is enabled

Optional:

- `custom_messages` (Block List) Customizable display texts for knowledge portal (see [below for nested schema](#nestedblock--support_center--custom_messages))
- `enabled_categories` (Block List) Featured categories for knowledge portal (previously support center) home screen (see [below for nested schema](#nestedblock--support_center--enabled_categories))
- `feedback_enabled` (Boolean) Whether or not requesting customer feedback on article content and article search results is enabled
- `knowledge_base_id` (String) The knowledge base for knowledge portal (previously support center)
- `label_filter` (Block List, Max: 1) Document label filter for knowledge portal. If set, only documents having at least one of the specified labels will be returned. (see [below for nested schema](#nestedblock--support_center--label_filter))
- `router_type` (String) Router type for knowledge portal
- `screens` (Block List) Available screens for the knowledge portal with its modules (see [below for nested schema](#nestedblock--support_center--screens))
- `style_setting` (Block List, Max: 1) Style attributes for knowledge portal (previously support center) (see [below for nested schema](#nestedblock--support_center--style_setting))

<a id="nestedblock--support_center--custom_messages"></a>
### Nested Schema for `support_center.custom_messages`

Required:

- `default_value` (String) Default value for the custom message
- `type` (String) The custom message type. (Welcome or Fallback)


<a id="nestedblock--support_center--enabled_categories"></a>
### Nested Schema for `support_center.enabled_categories`

Required:

- `category_id` (String) The knowledge base category id

Optional:

- `image_uri` (String) Source URL for the featured category


<a id="nestedblock--support_center--label_filter"></a>
### Nested Schema for `support_center.label_filter`

Required:

- `label_ids` (List of String) List of knowledge label IDs to filter by


<a id="nestedblock--support_center--screens"></a>
### Nested Schema for `support_center.screens`

Required:

- `module_settings` (Block List, Min: 1) Module settings for the screen, valid modules for each screenType: Home: Search, Categories, TopViewedArticles; Category: Search, Categories; SearchResults: Search, Results; Article: Search, Article; (see [below for nested schema](#nestedblock--support_center--screens--module_settings))
- `type` (String) The type of the screen

<a id="nestedblock--support_center--screens--module_settings"></a>
### Nested Schema for `support_center.screens.module_settings`

Required:

- `enabled` (Boolean) Whether or not knowledge portal (previously support center) screen module is enabled
- `type` (String) Screen module type

Optional:

- `compact_category_module_template_active` (Boolean) Whether the Support Center Compact Category Module Template is active or not
- `detailed_category_module_template` (Block List, Max: 1) Detailed category module template settings (see [below for nested schema](#nestedblock--support_center--screens--module_settings--detailed_category_module_template))

<a id="nestedblock--support_center--screens--module_settings--detailed_category_module_template"></a>
### Nested Schema for `support_center.screens.module_settings.detailed_category_module_template`

Required:

- `active` (Boolean) Whether the Support Center Detailed Category Module Template is active or not
- `sidebar_enabled` (Boolean) Whether the Support Center Detailed Category Module Sidebar is active or not




<a id="nestedblock--support_center--style_setting"></a>
### Nested Schema for `support_center.style_setting`

Optional:

- `global_style_setting` (Block List, Max: 1) Knowledge portal (previously support center) global customizations (see [below for nested schema](#nestedblock--support_center--style_setting--global_style_setting))
- `hero_style_setting` (Block List, Max: 1) Knowledge portal (previously support center) hero customizations (see [below for nested schema](#nestedblock--support_center--style_setting--hero_style_setting))

<a id="nestedblock--support_center--style_setting--global_style_setting"></a>
### Nested Schema for `support_center.style_setting.global_style_setting`

Required:

- `background_color` (String) Global background color, in hexadecimal format, eg #ffffff
- `font_family` (String) Global font family
- `primary_color` (String) Global primary color, in hexadecimal format, eg #ffffff
- `primary_color_dark` (String) Global dark primary color, in hexadecimal format, eg #ffffff
- `primary_color_light` (String) Global light primary color, in hexadecimal format, eg #ffffff
- `text_color` (String) Global text color, in hexadecimal format, eg #ffffff


<a id="nestedblock--support_center--style_setting--hero_style_setting"></a>
### Nested Schema for `support_center.style_setting.hero_style_setting`

Required:

- `background_color` (String) Background color for hero section, in hexadecimal format, eg #ffffff
- `image_uri` (String) Background image for hero section
- `text_color` (String) Text color for hero section, in hexadecimal format, eg #ffffff




<a id="nestedblock--video"></a>
### Nested Schema for `video`

Optional:

- `agent` (Block List, Max: 1) Video Settings for agent (see [below for nested schema](#nestedblock--video--agent))
- `channels` (List of String) List of channels through which video chat is available
- `enabled` (Boolean) Whether or not video is enabled
- `recording` (Block List, Max: 1) Video chat recording and customer consent settings (see [below for nested schema](#nestedblock--video--recording))
- `user` (Block List, Max: 1) Video Settings for user (see [below for nested schema](#nestedblock--video--user))

<a id="nestedblock--video--agent"></a>
### Nested Schema for `video.agent`

Optional:

- `allow_camera` (Boolean) Whether or not agent camera is allowed
- `allow_microphone` (Boolean) Whether or not agent microphone is allowed
- `allow_screen_share` (Boolean) Whether or not agent screen share is allowed
- `background` (String) Background for agent. Valid values: BLUR, NONE, IMAGE
- `background_image` (Block List, Max: 1) Background image settings for agent (see [below for nested schema](#nestedblock--video--agent--background_image))

<a id="nestedblock--video--agent--background_image"></a>
### Nested Schema for `video.agent.background_image`

Optional:

- `url` (String) BackgroundImage URL for agent video settings



<a id="nestedblock--video--recording"></a>
### Nested Schema for `video.recording`

Optional:

- `allowed` (Boolean) Whether or not video chat recording is allowed. Defaults to false when not set
- `consent_mode` (String) Customer consent behaviour when recording is allowed. Required when allowed is true. Valid values: Optional, Required, None


<a id="nestedblock--video--user"></a>
### Nested Schema for `video.user`

Optional:

- `allow_camera` (Boolean) Whether or not user camera is allowed
- `allow_microphone` (Boolean) Whether or not user microphone is allowed
- `allow_screen_share` (Boolean) Whether or not user screen share is allowed

