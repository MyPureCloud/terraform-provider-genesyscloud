package idp_purecloud

import (
	"github.com/hashicorp/go-cty/cty"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The resource_genesyscloud_idp_purecloud_utils.go file contains helper methods to build the request
sent to Genesys Cloud from the Terraform configuration.
*/

// buildIdpPurecloudRequest builds the PUT body from the attributes set in the configuration. The flags keep
// the provider's current value when they are left out, rather than being reset to false. The exception group
// IDs are sent only when configured, because the API keeps the stored list when the field is omitted; an
// explicit empty list clears it.
func buildIdpPurecloudRequest(rawConfig cty.Value, current *platformclientv2.Purecloud) platformclientv2.Purecloud {
	purecloud := platformclientv2.Purecloud{}

	if current != nil {
		purecloud.Disabled = current.Disabled
		purecloud.NativeLoginExceptionsEnabled = current.NativeLoginExceptionsEnabled
	}

	if value, ok := configuredBool(rawConfig, "disabled"); ok {
		purecloud.Disabled = platformclientv2.Bool(value)
	}
	if value, ok := configuredBool(rawConfig, "native_login_exceptions_enabled"); ok {
		purecloud.NativeLoginExceptionsEnabled = platformclientv2.Bool(value)
	}
	if groupIds, ok := configuredStringSet(rawConfig, "native_login_exception_group_ids"); ok {
		purecloud.NativeLoginExceptionGroupIds = &groupIds
	}

	return purecloud
}

// configuredAttr returns the attribute as set in the configuration, and false when the configuration or the
// attribute is absent, null or not yet known. Null-safe for operations that run without a configuration, such
// as import.
func configuredAttr(rawConfig cty.Value, key string) (cty.Value, bool) {
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return cty.NilVal, false
	}
	if t := rawConfig.Type(); !t.IsObjectType() || !t.HasAttribute(key) {
		return cty.NilVal, false
	}
	attr := rawConfig.GetAttr(key)
	if !attr.IsWhollyKnown() || attr.IsNull() {
		return cty.NilVal, false
	}
	return attr, true
}

// configuredBool returns a boolean attribute as set in the configuration
func configuredBool(rawConfig cty.Value, key string) (bool, bool) {
	attr, ok := configuredAttr(rawConfig, key)
	if !ok || !attr.Type().Equals(cty.Bool) {
		return false, false
	}
	return attr.True(), true
}

// configuredStringSet returns a set of strings as set in the configuration. An empty set is returned as an
// empty, non-nil slice so that it is sent to the API.
func configuredStringSet(rawConfig cty.Value, key string) ([]string, bool) {
	attr, ok := configuredAttr(rawConfig, key)
	if !ok || !attr.CanIterateElements() {
		return nil, false
	}
	values := make([]string, 0, attr.LengthInt())
	for it := attr.ElementIterator(); it.Next(); {
		_, element := it.Element()
		if element.IsNull() || !element.Type().Equals(cty.String) {
			continue
		}
		values = append(values, element.AsString())
	}
	return values, true
}
