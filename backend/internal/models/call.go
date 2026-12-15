package models

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

// mostAnswerBytes bounds what is read of a host's answer, well above the longest a model is asked for.
const mostAnswerBytes = 4 << 20

var hostNames = map[string]string{OpenRouterHost: "OpenRouter", GatewayHost: "the Vercel AI Gateway", CustomHost: "the Other host"}

// hostFailure reads either host's error body: OpenRouter and the Gateway's provider errors nest the message, the Gateway's own refusals do not.
type hostFailure struct {
	Message string `json:"message"`
	Error   struct {
		Message string `json:"message"`
	} `json:"error"`
}

func failureOf(kind string, status int, body []byte) error {
	var failure hostFailure
	message := string(bytes.TrimSpace(body))
	if json.Unmarshal(body, &failure) == nil {
		message = failure.Error.Message + failure.Message
	}
	if message == "" {
		message = http.StatusText(status)
	}
	return fmt.Errorf("The %s model answered %d: %s", kind, status, message)
}

func callHost(ctx context.Context, userDataDir string, pick func(savedSettings) ModelChoice, path, kind, method string, body func(model string, host string) (any, error), timeout time.Duration) ([]byte, error) {
	saved, err := readSaved(userDataDir)
	if err != nil {
		return nil, err
	}
	choice := pick(saved)
	endpoint, key := endpointOf(saved, choice, path)
	if key == "" {
		return nil, apperr.Invalidf("%s needs a key for %s, which is set in Settings, under Models.", method, hostNames[choice.Host])
	}
	if choice.Host == CustomHost && saved.CustomBaseURL == "" {
		return nil, apperr.Invalidf("The %s model is on the Other host, which has no base URL. It is set in Settings.", kind)
	}
	payload, err := body(choice.Model, choice.Host)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+key)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("The %s model could not be reached: %w", kind, err)
	}
	defer response.Body.Close()
	answered, err := io.ReadAll(io.LimitReader(response.Body, mostAnswerBytes))
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, failureOf(kind, response.StatusCode, answered)
	}
	return answered, nil
}
