package idp_purecloud

import (
	"context"
	"fmt"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The genesyscloud_idp_purecloud_proxy.go file contains the proxy structures and methods that interact
with the Genesys Cloud SDK. We use composition here for each function on the proxy so individual functions can be stubbed
out during testing.
*/

// internalProxy holds a proxy instance that can be used throughout the package
var internalProxy *idpPurecloudProxy

// Type definitions for each func on our proxy so we can easily mock them out later
type getIdpPurecloudFunc func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error)
type updateIdpPurecloudFunc func(ctx context.Context, p *idpPurecloudProxy, purecloud *platformclientv2.Purecloud) (*platformclientv2.APIResponse, error)
type deleteIdpPurecloudFunc func(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.APIResponse, error)

// idpPurecloudProxy contains all of the methods that call genesys cloud APIs.
type idpPurecloudProxy struct {
	clientConfig           *platformclientv2.Configuration
	identityProviderApi    *platformclientv2.IdentityProviderApi
	getIdpPurecloudAttr    getIdpPurecloudFunc
	updateIdpPurecloudAttr updateIdpPurecloudFunc
	deleteIdpPurecloudAttr deleteIdpPurecloudFunc
}

// newIdpPurecloudProxy initializes the idp purecloud proxy with all of the data needed to communicate with Genesys Cloud
func newIdpPurecloudProxy(clientConfig *platformclientv2.Configuration) *idpPurecloudProxy {
	api := platformclientv2.NewIdentityProviderApiWithConfig(clientConfig)
	return &idpPurecloudProxy{
		clientConfig:           clientConfig,
		identityProviderApi:    api,
		getIdpPurecloudAttr:    getIdpPurecloudFn,
		updateIdpPurecloudAttr: updateIdpPurecloudFn,
		deleteIdpPurecloudAttr: deleteIdpPurecloudFn,
	}
}

// getIdpPurecloudProxy acts as a singleton to for the internalProxy.  It also ensures
// that we can still proxy our tests by directly setting internalProxy package variable
func getIdpPurecloudProxy(clientConfig *platformclientv2.Configuration) *idpPurecloudProxy {
	return provider.SingletonOrFresh(&internalProxy, clientConfig, newIdpPurecloudProxy)
}

// getIdpPurecloud retrieves the Genesys Cloud identity provider
func (p *idpPurecloudProxy) getIdpPurecloud(ctx context.Context) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
	return p.getIdpPurecloudAttr(ctx, p)
}

// updateIdpPurecloud updates the Genesys Cloud identity provider
func (p *idpPurecloudProxy) updateIdpPurecloud(ctx context.Context, purecloud *platformclientv2.Purecloud) (*platformclientv2.APIResponse, error) {
	return p.updateIdpPurecloudAttr(ctx, p, purecloud)
}

// deleteIdpPurecloud deletes the stored Genesys Cloud identity provider, which restores the default
func (p *idpPurecloudProxy) deleteIdpPurecloud(ctx context.Context) (*platformclientv2.APIResponse, error) {
	return p.deleteIdpPurecloudAttr(ctx, p)
}

// getIdpPurecloudFn is the implementation for retrieving the Genesys Cloud identity provider
func getIdpPurecloudFn(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.Purecloud, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	return p.identityProviderApi.GetIdentityprovidersPurecloud()
}

// updateIdpPurecloudFn is an implementation of the function to update the Genesys Cloud identity provider.
// The response is not returned because the SDK parses it as a generic identity provider, which drops the
// native login exception fields; callers read the provider back instead.
func updateIdpPurecloudFn(ctx context.Context, p *idpPurecloudProxy, purecloud *platformclientv2.Purecloud) (*platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	_, resp, err := p.identityProviderApi.PutIdentityprovidersPurecloud(*purecloud)
	return resp, err
}

// deleteIdpPurecloudFn is an implementation function for deleting the stored Genesys Cloud identity provider
func deleteIdpPurecloudFn(ctx context.Context, p *idpPurecloudProxy) (*platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	_, resp, err := p.identityProviderApi.DeleteIdentityprovidersPurecloud()
	if err != nil {
		return resp, fmt.Errorf("failed to delete idp purecloud: %s", err)
	}

	return resp, nil
}
