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
