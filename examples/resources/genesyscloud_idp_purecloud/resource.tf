resource "genesyscloud_idp_purecloud" "purecloud" {
  disabled                         = true
  native_login_exceptions_enabled  = true
  native_login_exception_group_ids = [genesyscloud_group.example_group.id]
}
