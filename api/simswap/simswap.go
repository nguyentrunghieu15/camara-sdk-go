package simswap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/nguyentrunghieu15/camara-sdk-go/api"
)

// --- Request Structs ---

// CreateSimSwapDate represents the payload for retrieving the last swap date.
type CreateSimSwapDate struct {
	// Optional in 3-legged flow, required in 2-legged flow.
	PhoneNumber string `json:"phoneNumber,omitempty"`
}

// CreateCheckSimSwap represents the payload for checking if a swap occurred within a period.
type CreateCheckSimSwap struct {
	// Optional in 3-legged flow, required in 2-legged flow.
	PhoneNumber string `json:"phoneNumber,omitempty"`
	// Period in hours (1-2400).
	MaxAge int `json:"maxAge,omitempty"`
}

// --- Response Structs ---

// SimSwapInfo contains the timestamp of the latest SIM swap.
type SimSwapInfo struct {
	// LatestSimChange can be null according to the spec, so we use a pointer.
	LatestSimChange *time.Time `json:"latestSimChange"`
	// MonitoredPeriod is the timeframe in days supported by the MNO.
	MonitoredPeriod int `json:"monitoredPeriod,omitempty"`
}

// CheckSimSwapInfo represents the boolean result of a SIM swap check.
type CheckSimSwapInfo struct {
	// Swapped indicates if a swap happened within the maxAge period.
	Swapped bool `json:"swapped"`
}

// BuildRetrieveDateRequest constructs the http.Request for the /retrieve-date endpoint.
// Note: phoneNumber is optional in the body if using a 3-legged token.
func BuildRetrieveDateRequest(ctx context.Context, apiRoot, token, correlator string, data CreateSimSwapDate) (*http.Request, error) {
	url := fmt.Sprintf("%s/retrieve-date", apiRoot)

	bodyBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("request creation error: %w", err)
	}

	// Apply headers with body flag set to true
	api.ApplyCommonHeaders(req, token, correlator, string(api.APPLICATION_JSON_CONTENT_TYPE))

	return req, nil
}

// BuildCheckSimSwapRequest constructs the http.Request for the /check endpoint.
// Note: maxAge is between 1 and 2400 hours.
func BuildCheckSimSwapRequest(ctx context.Context, apiRoot, token, correlator string, data CreateCheckSimSwap) (*http.Request, error) {
	url := fmt.Sprintf("%s/check", apiRoot)

	bodyBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("request creation error: %w", err)
	}

	// Apply headers with body flag set to true
	api.ApplyCommonHeaders(req, token, correlator, string(api.APPLICATION_JSON_CONTENT_TYPE))

	return req, nil
}
