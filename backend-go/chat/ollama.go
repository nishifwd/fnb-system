// Package chat is the customer chatbot: a local Ollama model that answers from the
// restaurant's own knowledge and may call booking tools.
package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"

	"app/services"
)

// UnavailableError means Ollama could not be reached or answered with an error.
type UnavailableError struct {
	Reason string
	Err    error
}

func (e *UnavailableError) Error() string { return e.Reason }

func (e *UnavailableError) Unwrap() error { return e.Err }

// Message is one entry of the conversation sent to the model.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitzero"`
	ToolName  string     `json:"tool_name,omitzero"`
}

type ToolCall struct {
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name string `json:"name"`
	// Arguments is a JSON object, or text holding one, depending on the model.
	Arguments any `json:"arguments"`
}

type chatPayload struct {
	Model     string         `json:"model"`
	Messages  []Message      `json:"messages"`
	Stream    bool           `json:"stream"`
	KeepAlive string         `json:"keep_alive"`
	Options   map[string]any `json:"options"`
	Tools     []toolSpec     `json:"tools,omitzero"`
	Think     *bool          `json:"think,omitzero"`
}

type chatResponse struct {
	Message struct {
		Content   string     `json:"content"`
		ToolCalls []ToolCall `json:"tool_calls"`
	} `json:"message"`
}

type embedPayload struct {
	Model     string   `json:"model"`
	Input     []string `json:"input"`
	KeepAlive string   `json:"keep_alive"`
}

type embedResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func ask(ctx context.Context, messages []Message, tools []toolSpec) (content string, calls []ToolCall, err error) {
	settings := services.From(ctx).Ollama
	payload := chatPayload{
		Model:     settings.ChatModel,
		Messages:  messages,
		KeepAlive: "30m",
		Options:   map[string]any{"temperature": 0.2, "num_ctx": 8192},
		Tools:     tools,
		Think:     settings.Think,
	}

	response, err := post[chatResponse](ctx, "/api/chat", payload)
	if err != nil {
		return "", nil, err
	}

	return response.Message.Content, response.Message.ToolCalls, nil
}

func embed(ctx context.Context, inputs []string) ([][]float64, error) {
	payload := embedPayload{Model: services.From(ctx).Ollama.EmbedModel, Input: inputs, KeepAlive: "30m"}

	response, err := post[embedResponse](ctx, "/api/embed", payload)

	return response.Embeddings, err
}

func post[R any](ctx context.Context, path string, payload any) (R, error) {
	var decoded R

	settings := services.From(ctx).Ollama
	base := strings.TrimRight(settings.URL, "/")
	response, err := httpclient.AcceptJSON().
		ConnectTimeout(3*time.Second).
		Timeout(settings.Timeout).
		JSON(payload).
		Post(ctx, base+path)
	if err != nil {
		var connection *httpclient.ConnectionError
		if errors.As(err, &connection) {
			return decoded, &UnavailableError{Reason: fmt.Sprintf("Ollama is not reachable at %s. Start Ollama and try again.", settings.URL), Err: err}
		}

		return decoded, err
	}

	if !response.Successful() {
		detail := fmt.Sprintf("%d %s", response.Status, response.Text())
		if failure, err := response.JSON[errorResponse](); err == nil && failure.Error != "" {
			detail = failure.Error
		}

		return decoded, &UnavailableError{Reason: "Ollama returned an error: " + detail}
	}

	if len(response.Body) == 0 {
		return decoded, nil
	}

	return response.JSON[R]()
}
