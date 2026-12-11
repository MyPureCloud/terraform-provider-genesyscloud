package routing_skill

import (
	"context"
	"fmt"
	"log"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	rc "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_cache"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/page_size"

	"github.com/mypurecloud/platform-client-sdk-go/v205/platformclientv2"
)

type getAllRoutingSkillsFunc func(ctx context.Context, p *routingSkillProxy, name string) (*[]platformclientv2.Routingskill, *platformclientv2.APIResponse, error)
type createRoutingSkillFunc func(ctx context.Context, p *routingSkillProxy, routingSkill *platformclientv2.Createroutingskill) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error)
type updateRoutingSkillFunc func(ctx context.Context, p *routingSkillProxy, skillId string, routingSkill *platformclientv2.Updateskilldivisionrequest) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error)
type getRoutingSkillByIdFunc func(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error)
type getRoutingSkillIdByNameFunc func(ctx context.Context, p *routingSkillProxy, name string) (string, *platformclientv2.APIResponse, bool, error)
type deleteRoutingSkillFunc func(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.APIResponse, error)

// internalProxy lets tests substitute a mocked proxy. It is nil in production, so
// getRoutingSkillProxy keeps returning a fresh proxy per call as it always has.
var internalProxy *routingSkillProxy

var routingSkillCache = rc.NewResourceCache[platformclientv2.Routingskill]()

// routingSkillProxy contains all of the methods that call genesys cloud APIs.
type routingSkillProxy struct {
	clientConfig                *platformclientv2.Configuration
	routingApi                  *platformclientv2.RoutingApi
	createRoutingSkillAttr      createRoutingSkillFunc
	updateRoutingSkillAttr      updateRoutingSkillFunc
	getAllRoutingSkillsAttr     getAllRoutingSkillsFunc
	getRoutingSkillIdByNameAttr getRoutingSkillIdByNameFunc
	getRoutingSkillByIdAttr     getRoutingSkillByIdFunc
	deleteRoutingSkillAttr      deleteRoutingSkillFunc
	routingSkillCache           rc.CacheInterface[platformclientv2.Routingskill]
}

// newRoutingSkillProxy initializes the routing skill proxy with all of the data needed to communicate with Genesys Cloud
func newRoutingSkillProxy(clientConfig *platformclientv2.Configuration) *routingSkillProxy {
	api := platformclientv2.NewRoutingApiWithConfig(clientConfig)
	return &routingSkillProxy{
		clientConfig:                clientConfig,
		routingApi:                  api,
		createRoutingSkillAttr:      createRoutingSkillFn,
		updateRoutingSkillAttr:      updateRoutingSkillFn,
		getAllRoutingSkillsAttr:     getAllRoutingSkillsFn,
		getRoutingSkillIdByNameAttr: getRoutingSkillIdByNameFn,
		getRoutingSkillByIdAttr:     getRoutingSkillByIdFn,
		deleteRoutingSkillAttr:      deleteRoutingSkillFn,
		routingSkillCache:           routingSkillCache,
	}
}

func getRoutingSkillProxy(clientConfig *platformclientv2.Configuration) *routingSkillProxy {
	if internalProxy != nil {
		return internalProxy
	}
	return newRoutingSkillProxy(clientConfig)
}

func (p *routingSkillProxy) getAllRoutingSkills(ctx context.Context, name string) (*[]platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	return p.getAllRoutingSkillsAttr(ctx, p, name)
}

func (p *routingSkillProxy) createRoutingSkill(ctx context.Context, routingSkill *platformclientv2.Createroutingskill) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	return p.createRoutingSkillAttr(ctx, p, routingSkill)
}

func (p *routingSkillProxy) updateRoutingSkill(ctx context.Context, skillId string, routingSkill *platformclientv2.Updateskilldivisionrequest) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	return p.updateRoutingSkillAttr(ctx, p, skillId, routingSkill)
}

func (p *routingSkillProxy) getRoutingSkillById(ctx context.Context, id string) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	return p.getRoutingSkillByIdAttr(ctx, p, id)
}

func (p *routingSkillProxy) getRoutingSkillIdByName(ctx context.Context, name string) (string, *platformclientv2.APIResponse, bool, error) {
	return p.getRoutingSkillIdByNameAttr(ctx, p, name)
}

func (p *routingSkillProxy) deleteRoutingSkill(ctx context.Context, id string) (*platformclientv2.APIResponse, error) {
	return p.deleteRoutingSkillAttr(ctx, p, id)
}

func getAllRoutingSkillsFn(ctx context.Context, p *routingSkillProxy, name string) (*[]platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	var allRoutingSkills []platformclientv2.Routingskill
	pageSize := page_size.ForResource(ResourceType, 500)

	routingSkills, resp, err := p.routingApi.GetRoutingSkills(pageSize, 1, name, nil)
	if err != nil {
		return nil, resp, err
	}

	if routingSkills.Entities == nil || len(*routingSkills.Entities) == 0 {
		return &allRoutingSkills, resp, nil
	}

	allRoutingSkills = append(allRoutingSkills, *routingSkills.Entities...)

	totalPages := 1
	if routingSkills.PageCount != nil {
		totalPages = *routingSkills.PageCount
	}

	allRoutingSkills, resp, err = provider.FetchPagesConcurrently(ctx, ResourceType, allRoutingSkills, resp, totalPages, p.clientConfig,
		func(ctx context.Context, clientConfig *platformclientv2.Configuration, pageNum int) ([]platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
			ctx = provider.EnsureResourceContext(ctx, ResourceType)
			pageProxy := newRoutingSkillProxy(clientConfig)
			pageSkills, pageResp, pageErr := pageProxy.routingApi.GetRoutingSkills(pageSize, pageNum, name, nil)
			if pageErr != nil {
				return nil, pageResp, fmt.Errorf("failed to get page of routing skills: %w", pageErr)
			}

			if pageSkills.Entities == nil || len(*pageSkills.Entities) == 0 {
				return []platformclientv2.Routingskill{}, pageResp, nil
			}

			return *pageSkills.Entities, pageResp, nil
		},
	)
	if err != nil {
		return nil, resp, err
	}

	for _, skill := range allRoutingSkills {
		rc.SetCache(p.routingSkillCache, *skill.Id, skill)
	}

	return &allRoutingSkills, resp, nil
}

func createRoutingSkillFn(ctx context.Context, p *routingSkillProxy, routingSkill *platformclientv2.Createroutingskill) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	return p.routingApi.PostRoutingSkills(*routingSkill)
}

func updateRoutingSkillFn(ctx context.Context, p *routingSkillProxy, skillId string, routingSkill *platformclientv2.Updateskilldivisionrequest) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	return p.routingApi.PatchRoutingSkill(skillId, *routingSkill)
}

func getRoutingSkillByIdFn(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.Routingskill, *platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	if skill := rc.GetCacheItem(p.routingSkillCache, id); skill != nil {
		return skill, nil, nil
	}
	return p.routingApi.GetRoutingSkill(id)
}

func getRoutingSkillIdByNameFn(ctx context.Context, p *routingSkillProxy, name string) (string, *platformclientv2.APIResponse, bool, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	routingSkills, resp, err := getAllRoutingSkillsFn(ctx, p, name)
	if err != nil {
		return "", resp, false, err
	}

	noneFoundError := fmt.Errorf("no routing skills found with name '%s'", name)

	if routingSkills == nil || len(*routingSkills) == 0 {
		return "", resp, true, noneFoundError
	}

	for _, routingSkill := range *routingSkills {
		if *routingSkill.Name == name {
			log.Printf("Retrieved the routing skill id %s by name %s", *routingSkill.Id, name)
			return *routingSkill.Id, resp, false, nil
		}
	}

	return "", resp, true, noneFoundError
}

func deleteRoutingSkillFn(ctx context.Context, p *routingSkillProxy, id string) (*platformclientv2.APIResponse, error) {
	// Set resource context for SDK debug logging
	ctx = provider.EnsureResourceContext(ctx, ResourceType)

	resp, err := p.routingApi.DeleteRoutingSkill(id)
	if err != nil {
		return resp, err
	}
	rc.DeleteCacheItem(p.routingSkillCache, id)
	return nil, nil
}
