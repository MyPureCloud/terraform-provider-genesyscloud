resource "genesyscloud_processautomation_scheduled_trigger" "example-scheduled-trigger" {
  name        = "Example Scheduled Trigger"
  description = "Runs the workflow at 09:00 and 09:30 every day"
  enabled     = true
  target {
    id   = genesyscloud_flow.workflow_flow.id
    type = "Workflow"
    workflow_target_settings {
      data_format = "TopLevelPrimitives"
    }
  }
  schedule {
    minutes       = "0,30"
    hours         = "9"
    days_of_month = "*"
    months        = "*"
    days_of_week  = "?"
    timezone      = "America/New_York"
  }
}
