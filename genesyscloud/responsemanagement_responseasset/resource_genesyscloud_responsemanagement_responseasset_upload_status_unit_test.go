package responsemanagement_responseasset

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

type statusReply struct {
	status     *platformclientv2.Responseassetstatus
	statusCode int
	err        error
}

func statusOf(s string) statusReply {
	return statusReply{status: &platformclientv2.Responseassetstatus{Status: &s}, statusCode: http.StatusOK}
}

// proxyReturning replays the given replies in order and then keeps returning the last one.
func proxyReturning(t *testing.T, replies ...statusReply) (*responsemanagementResponseassetProxy, *int) {
	t.Helper()
	calls := 0
	return &responsemanagementResponseassetProxy{
		getRespManagementRespAssetStatusAttr: func(_ context.Context, _ *responsemanagementResponseassetProxy, id string) (*platformclientv2.Responseassetstatus, *platformclientv2.APIResponse, error) {
			if id != "asset-id" {
				t.Fatalf("expected asset id %q, got %q", "asset-id", id)
			}
			r := replies[min(calls, len(replies)-1)]
			calls++
			return r.status, &platformclientv2.APIResponse{StatusCode: r.statusCode}, r.err
		},
	}, &calls
}

func TestUnitWaitForResponseAssetUpload(t *testing.T) {
	failed := "Failed"
	errorCode := "UNSUPPORTED_FILE_FORMAT"
	errorMessage := "File format is not supported"

	tests := []struct {
		name             string
		replies          []statusReply
		timeout          time.Duration
		isErrorExpected  bool
		isRejectedWanted bool
		wantErrContains  []string
		minCalls         int
	}{
		{
			name:     "uploaded immediately",
			replies:  []statusReply{statusOf("Uploaded")},
			timeout:  5 * time.Second,
			minCalls: 1,
		},
		{
			name:     "in progress then uploaded",
			replies:  []statusReply{statusOf("InProgress"), statusOf("Uploaded")},
			timeout:  10 * time.Second,
			minCalls: 2,
		},
		{
			name:     "status not found yet then uploaded",
			replies:  []statusReply{{statusCode: http.StatusNotFound, err: errors.New("not found")}, statusOf("Uploaded")},
			timeout:  10 * time.Second,
			minCalls: 2,
		},
		{
			name:     "empty status is retried until uploaded",
			replies:  []statusReply{{statusCode: http.StatusOK}, statusOf("Uploaded")},
			timeout:  10 * time.Second,
			minCalls: 2,
		},
		{
			name: "rejected by genesys cloud surfaces error code and message",
			replies: []statusReply{{
				status:     &platformclientv2.Responseassetstatus{Status: &failed, ErrorCode: &errorCode, ErrorMessage: &errorMessage},
				statusCode: http.StatusOK,
			}},
			timeout:          5 * time.Second,
			isErrorExpected:  true,
			isRejectedWanted: true,
			wantErrContains:  []string{"asset-id", errorCode, errorMessage},
			minCalls:         1,
		},
		{
			name:     "forbidden skips the status check",
			replies:  []statusReply{{statusCode: http.StatusForbidden, err: errors.New("only owner can get asset upload status")}},
			timeout:  5 * time.Second,
			minCalls: 1,
		},
		{
			name:            "unexpected API error is not retried",
			replies:         []statusReply{{statusCode: http.StatusInternalServerError, err: errors.New("boom")}},
			timeout:         5 * time.Second,
			isErrorExpected: true,
			wantErrContains: []string{"failed to get upload status", "boom"},
			minCalls:        1,
		},
		{
			name:            "unknown status falls back to an error",
			replies:         []statusReply{statusOf("Quarantined")},
			timeout:         5 * time.Second,
			isErrorExpected: true,
			wantErrContains: []string{`unknown upload status "Quarantined"`},
			minCalls:        1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			proxy, calls := proxyReturning(t, tt.replies...)

			isRejected, diags := waitForResponseAssetUpload(context.Background(), proxy, "asset-id", tt.timeout)

			if diags.HasError() != tt.isErrorExpected {
				t.Fatalf("expected error=%v, got diags: %v", tt.isErrorExpected, diags)
			}
			if isRejected != tt.isRejectedWanted {
				t.Errorf("expected isRejected=%v, got %v", tt.isRejectedWanted, isRejected)
			}
			if *calls < tt.minCalls {
				t.Errorf("expected at least %d status calls, got %d", tt.minCalls, *calls)
			}
			msg := fmt.Sprintf("%v", diags)
			for _, want := range tt.wantErrContains {
				if !strings.Contains(msg, want) {
					t.Errorf("expected error to contain %q, got: %s", want, msg)
				}
			}
		})
	}
}
