package responsemanagement_responseasset

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	uploadStatusInProgress = "InProgress"
	uploadStatusUploaded   = "Uploaded"
	uploadStatusFailed     = "Failed"

	// Genesys Cloud validates file type and size asynchronously after the S3 PUT; file attachments can be up to 100 MB.
	// util.WithRetries re-runs a timed-out wait up to twice more, so the worst case is 3x this value.
	uploadStatusTimeout = 2 * time.Minute
)

// waitForResponseAssetUpload polls the asset upload status until Genesys Cloud has finished processing the file.
// Genesys Cloud rejects unsupported file types and oversized files asynchronously, so without this the
// failure only shows up later as a read that 404s until it times out.
// isRejected is true only when Genesys Cloud reported the upload as Failed, in which case no asset was created.
func waitForResponseAssetUpload(ctx context.Context, proxy *responsemanagementResponseassetProxy, assetId string, timeout time.Duration) (isRejected bool, diags diag.Diagnostics) {
	diags = util.WithRetries(ctx, timeout, func() *retry.RetryError {
		status, resp, err := proxy.getRespManagementRespAssetStatus(ctx, assetId)
		if err != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(fmt.Errorf("upload status for response asset %s is not available yet: %w", assetId, err))
			}
			if resp != nil && resp.StatusCode == http.StatusForbidden {
				// Genesys Cloud only lets the asset owner read the upload status. Don't block the apply on that;
				// the read that follows still waits for the asset to exist.
				log.Printf("Not permitted to read upload status for response asset %s, skipping upload status check: %v", assetId, err)
				return nil
			}
			return retry.NonRetryableError(fmt.Errorf("failed to get upload status for response asset %s: %w", assetId, err))
		}

		if status == nil || status.Status == nil {
			return retry.RetryableError(fmt.Errorf("upload status for response asset %s was empty", assetId))
		}

		switch *status.Status {
		case uploadStatusUploaded:
			return nil
		case uploadStatusInProgress:
			return retry.RetryableError(fmt.Errorf("response asset %s is still being processed", assetId))
		case uploadStatusFailed:
			isRejected = true
			return retry.NonRetryableError(fmt.Errorf("response asset %s was rejected by Genesys Cloud | errorCode: %s | errorMessage: %s",
				assetId, valueOrEmpty(status.ErrorCode), valueOrEmpty(status.ErrorMessage)))
		default:
			log.Printf("Unknown upload status %q for response asset %s | errorCode: %s | errorMessage: %s",
				*status.Status, assetId, valueOrEmpty(status.ErrorCode), valueOrEmpty(status.ErrorMessage))
			return retry.NonRetryableError(fmt.Errorf("unknown upload status %q for response asset %s", *status.Status, assetId))
		}
	})
	return isRejected, diags
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
