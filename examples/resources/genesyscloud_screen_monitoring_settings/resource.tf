resource "genesyscloud_screen_monitoring_settings" "example_screen_monitoring_settings" {
  enable_agent_notifications                  = true
  max_simultaneous_screen_monitoring_sessions = 10
}
