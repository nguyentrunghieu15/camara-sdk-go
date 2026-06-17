package numberverification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/nguyentrunghieu15/camara-sdk-go/api"
)

type VerifyRequest struct {
	PhoneNumber       string `json:"phoneNumber,omitempty"`
	HashedPhoneNumber string `json:"hashedPhoneNumber,omitempty"`
}

type VerifyResponse struct {
	DevicePhoneNumberVerified bool `json:"devicePhoneNumberVerified"`
}

type ShareResponse struct {
	DevicePhoneNumber string `json:"devicePhoneNumber"`
}

// BuildVerifyRequest constructs the http.Request for the /verify endpoint.
func BuildVerifyRequest(ctx context.Context, apiRoot, token, correlator string, data VerifyRequest) (*http.Request, error) {
	url := fmt.Sprintf("%s/verify", apiRoot)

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

// BuildSharePhoneNumberRequest constructs the http.Request for the /device-phone-number endpoint.
func BuildSharePhoneNumberRequest(ctx context.Context, apiRoot, token, correlator string) (*http.Request, error) {
	url := fmt.Sprintf("%s/device-phone-number", apiRoot)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("request creation error: %w", err)
	}

	// Apply headers with body flag set to false
	api.ApplyCommonHeaders(req, token, correlator, string(api.APPLICATION_JSON_CONTENT_TYPE))

	return req, nil
}
