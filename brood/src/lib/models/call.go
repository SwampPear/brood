package models

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Well above the longest answer a model is asked for.
const mostAnswerBytes = 4 << 20

// Where each host takes its calls.
const (
	openRouter       = "https://openrouter.ai/api/v1"
	gatewayDecisions = "https://ai-gateway.vercel.sh/typesafe/v1/systemone"
	gatewayChat      = "https://ai-gateway.vercel.sh/v1/chat/completions"
)

// What a model is asked to do.
type role string

const (
	roleDecision  role = "decision"
	roleReasoning role = "reasoning"
)

// A call a role's model can be asked with.
type call struct {
	role     role
	choice   Choice
	hostName string // as the person is told of it
	endpoint string
	key      string
}

// A host's error: OpenRouter and the Gateway's providers nest the message, and the Gateway's own refusals do not.
type hostFailure struct {
	Message string `json:"message"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Returns the call for a role's model as the settings have it, or says what the settings lack.
func (m *Models) callFor(role role) (call, error) {
	// read the settings
	saved, err := m.saved()
	if err != nil {
		return call{}, err
	}
	choice := saved.Decision
	if role == roleReasoning {
		choice = saved.Reasoning
	}
	asked := call{role: role, choice: choice, hostName: nameOf(choice.Host)}

	// find the key
	key, kept := saved.Keys[choice.Host]
	if !kept {
		return call{}, fmt.Errorf("the %s model needs a key for %s, which is set in Profile Settings, under Models", role, asked.hostName)
	}
	asked.key = key

	// find the endpoint
	if choice.Host == HostCustom && saved.CustomBaseURL == "" {
		return call{}, fmt.Errorf("the %s model is on the Other host, which has no base URL. It is set in Profile Settings, under Models", role)
	}
	asked.endpoint = endpointOf(role, choice.Host, saved.CustomBaseURL)

	return asked, nil
}

// Returns a host's name as the person is told of it.
func nameOf(host Host) string {
	switch host {
	case HostGateway:
		return "the Vercel AI Gateway"
	case HostCustom:
		return "the Other host"
	}

	return "OpenRouter"
}

// Returns where a host takes a role's calls.
func endpointOf(role role, host Host, customBaseURL string) string {
	path := "decisions"
	if role == roleReasoning {
		path = "chat/completions"
	}

	switch {
	case host == HostGateway && role == roleDecision:
		return gatewayDecisions
	case host == HostGateway:
		return gatewayChat
	case host == HostCustom:
		return strings.TrimRight(customBaseURL, "/") + "/" + path
	}

	return openRouter + "/" + path
}

// Sends the body to the call's model and reads its JSON answer into answered. The time limit holds until the whole answer is read.
func (m *Models) ask(asked call, body any, timeLimit time.Duration, answered any) error {
	// send it with the key
	ctx, cancel := context.WithTimeout(context.Background(), timeLimit)
	defer cancel()
	response, err := m.send(ctx, asked, body)
	if err != nil {
		return unreached(asked, timeLimit, err)
	}
	defer response.Body.Close()

	// read the answer
	answer, err := io.ReadAll(io.LimitReader(response.Body, mostAnswerBytes+1))
	if err != nil {
		return unreached(asked, timeLimit, err)
	}
	if response.StatusCode != http.StatusOK {
		return failureOf(asked.role, response.StatusCode, answer)
	}
	if len(answer) > mostAnswerBytes || json.Unmarshal(answer, answered) != nil {
		return fmt.Errorf("the %s model's answer is not one brood reads", asked.role)
	}

	return nil
}

// Posts the body to the call's endpoint as JSON, with the call's key.
func (m *Models) send(ctx context.Context, asked call, body any) (*http.Response, error) {
	content, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, asked.endpoint, bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+asked.key)
	request.Header.Set("Content-Type", "application/json")

	return m.client.Do(request)
}

// Returns the error for a model that gave no answer: it took too long, or its host could not be reached.
func unreached(asked call, timeLimit time.Duration, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("the %s model did not answer in %.0f seconds", asked.role, timeLimit.Seconds())
	}

	return fmt.Errorf("the %s model could not be reached on %s", asked.role, asked.hostName)
}

// Returns the error for a host's refusal, in the host's words.
func failureOf(role role, status int, body []byte) error {
	// read the host's message, or take the body as it is
	said := strings.TrimSpace(string(body))
	var failure hostFailure
	if json.Unmarshal(body, &failure) == nil {
		said = failure.Message
		if failure.Error != nil {
			said = failure.Error.Message
		}
	}

	// say the status alone when the host said nothing
	if said == "" {
		said = http.StatusText(status)
	}
	if said == "" {
		said = "nothing more"
	}

	return fmt.Errorf("the %s model answered %d: %s", role, status, said)
}
