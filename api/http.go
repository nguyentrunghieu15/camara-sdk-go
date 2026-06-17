package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var DefaultHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

type ContentType string

const APPLICATION_JSON_CONTENT_TYPE ContentType = "application/json"

func ApplyCommonHeaders(req *http.Request, token, correlator string, contentType string) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if correlator != "" {
		req.Header.Set("x-correlator", correlator)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
}

func DoRequest(client *http.Client, req *http.Request, response any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unable to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp Error
		err = json.Unmarshal(body, &errResp)
		if err != nil || errResp.Code == "" {
			return fmt.Errorf("http status not ok: %s %s", resp.Status, body)
		}
		return &errResp
	}

	err = json.Unmarshal(body, response)
	if err != nil {
		return fmt.Errorf("failed to unmarshal response: %v %s", err, body)
	}
	return nil
}
