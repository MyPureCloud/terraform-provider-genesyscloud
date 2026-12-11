package knowledge_document_variation

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/stretchr/testify/assert"
)

func unitTestVariation(text string, versionID string, modified time.Time) *platformclientv2.Documentvariationresponse {
	v := &platformclientv2.Documentvariationresponse{
		Id:           platformclientv2.String("variation-1"),
		DateModified: &modified,
		Body: &platformclientv2.Documentbody{
			Blocks: &[]platformclientv2.Documentbodyblock{
				{
					VarType: platformclientv2.String("Paragraph"),
					Paragraph: &platformclientv2.Documentbodyparagraph{
						Blocks: &[]platformclientv2.Documentcontentblock{
							{
								VarType: platformclientv2.String("Text"),
								Text:    &platformclientv2.Documenttext{Text: platformclientv2.String(text)},
							},
						},
					},
				},
			},
		},
	}
	if versionID != "" {
		v.DocumentVersion = &platformclientv2.Addressableentityref{Id: platformclientv2.String(versionID)}
	}
	return v
}

// unitTestProxy returns a proxy whose getVariationRequestById returns the given variation or error per state.
func unitTestProxy(published, draft *platformclientv2.Documentvariationresponse, draftMissing bool) *variationRequestProxy {
	return &variationRequestProxy{
		getVariationRequestByIdAttr: func(_ context.Context, _ *variationRequestProxy, _, _, _, state string, _ []string) (*platformclientv2.Documentvariationresponse, *platformclientv2.APIResponse, error) {
			switch state {
			case "Published":
				if published == nil {
					return nil, &platformclientv2.APIResponse{StatusCode: http.StatusNotFound}, fmt.Errorf("not found")
				}
				return published, nil, nil
			case "Draft":
				if draftMissing {
					return nil, &platformclientv2.APIResponse{StatusCode: http.StatusNotFound}, fmt.Errorf("not found")
				}
				return draft, nil, nil
			}
			return nil, nil, fmt.Errorf("unexpected state %q", state)
		},
	}
}

func hasVersion(v *platformclientv2.Documentvariationresponse) bool {
	return v.DocumentVersion != nil && v.DocumentVersion.Id != nil && *v.DocumentVersion.Id != ""
}

// Same content and equal timestamps: the draft is only the copy left by publishing, so published must win.
func TestUnitGetLatestVariationTieReturnsPublished(t *testing.T) {
	now := time.Now()
	p := unitTestProxy(unitTestVariation("old", "v1", now), unitTestVariation("old", "", now), false)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.True(t, hasVersion(got), "expected the published variation")
}

// Same content but the draft copy is slightly newer: published must still win.
func TestUnitGetLatestVariationNewerIdenticalDraftReturnsPublished(t *testing.T) {
	now := time.Now()
	p := unitTestProxy(unitTestVariation("old", "v1", now), unitTestVariation("old", "", now.Add(time.Second)), false)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.True(t, hasVersion(got), "expected the published variation")
}

// Draft has different content and is newer: real unpublished edit, so the draft is returned.
func TestUnitGetLatestVariationDifferentNewerDraftReturnsDraft(t *testing.T) {
	now := time.Now()
	p := unitTestProxy(unitTestVariation("old", "v1", now), unitTestVariation("new", "", now.Add(time.Second)), false)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.False(t, hasVersion(got), "expected the draft variation")
}

// Draft has different content but the published one is newer: published is returned.
func TestUnitGetLatestVariationDifferentOlderDraftReturnsPublished(t *testing.T) {
	now := time.Now()
	p := unitTestProxy(unitTestVariation("old", "v1", now.Add(time.Second)), unitTestVariation("new", "", now), false)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.True(t, hasVersion(got), "expected the published variation")
}

// No published variation exists (never published): the draft is returned.
func TestUnitGetLatestVariationNoPublishedReturnsDraft(t *testing.T) {
	p := unitTestProxy(nil, unitTestVariation("new", "", time.Now()), false)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.False(t, hasVersion(got), "expected the draft variation")
}

// Published exists and the draft is 404: the published variation is returned instead of an error.
func TestUnitGetLatestVariationNoDraftReturnsPublished(t *testing.T) {
	p := unitTestProxy(unitTestVariation("old", "v1", time.Now()), nil, true)

	got, _, err := getLatestPublishedOrDraftVariationFn(context.Background(), p, &resourceIDs{})
	assert.NoError(t, err)
	assert.True(t, hasVersion(got), "expected the published variation")
}

func TestUnitVariationContentEqualIgnoresIdsAndDates(t *testing.T) {
	now := time.Now()
	a := unitTestVariation("same", "v1", now)
	b := unitTestVariation("same", "", now.Add(time.Hour))
	b.Id = platformclientv2.String("other-id")
	assert.True(t, variationContentEqual(a, b))
	assert.False(t, variationContentEqual(a, unitTestVariation("different", "", now)))
	assert.False(t, variationContentEqual(a, nil))
}

// The cache is keyed by id only, so it must not answer a Published request with a draft or vice versa.
func TestUnitCachedVariationMatchesState(t *testing.T) {
	published := unitTestVariation("x", "v1", time.Now())
	draft := unitTestVariation("x", "", time.Now())

	assert.True(t, cachedVariationMatchesState(published, "Published"))
	assert.False(t, cachedVariationMatchesState(draft, "Published"))
	assert.True(t, cachedVariationMatchesState(draft, "Draft"))
	assert.False(t, cachedVariationMatchesState(published, "Draft"))
	assert.True(t, cachedVariationMatchesState(draft, ""))
	assert.True(t, cachedVariationMatchesState(published, ""))
}
