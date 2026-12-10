package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/leoelsolh/inject-llm/go/conf"
)

// Message holds the Ollama message structure
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest formats the HTTP request sent to Ollama API
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// ChatResponse defines the response from Ollama
type ChatResponse struct {
	Message Message `json:"message"`
	Done    bool    `json:"done"`
}

var fetchClient = &http.Client{Timeout: 10 * time.Second}

// chat handles ollama conversation requests
func chat(model string, messages []Message) (string, error) {
	req := ChatRequest{
		Model:    model,
		Stream:   false,
		Messages: messages,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("build model request body: %w", err)
	}

	resp, err := http.Post(conf.OllamaURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("post request to ollama API: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read model response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("POST to %s failed [%d]: %s", conf.OllamaURL, resp.StatusCode, string(respBytes))
	}

	var cr ChatResponse
	err = json.Unmarshal(respBytes, &cr)
	if err != nil {
		return "", fmt.Errorf("parse model response: %w", err)
	}
	return cr.Message.Content, nil
}

// runAgent contacts the Ollama API with the user prompt, system prompt, and chat context, and if the
// model calls the tool, it fetches the URL and sends the page back for a final answer. The int is the
// fetch's HTTP status, with 0 meaning no tool call was made, and -1 if the fetch failed.
func runAgent(model, prompt string) (string, int, error) {
	messages := []Message{
		{Role: "system", Content: conf.SystemPrompt},
		{Role: "user", Content: prompt},
	}
	content, err := chat(model, messages)
	if err != nil {
		return "", 0, fmt.Errorf("first model call: %w", err)
	}
	match := toolPattern.FindStringSubmatch(content)
	if match == nil {
		return content, 0, nil
	}
	targetURL := match[1]
	fetchResp, err := fetchClient.Get(targetURL)
	if err != nil {
		return "<fetch failed>", -1, fmt.Errorf("fetch model-requested url (%s): %w", targetURL, err)
	}
	defer fetchResp.Body.Close()

	status := fetchResp.StatusCode
	fetchBytes, err := io.ReadAll(fetchResp.Body)
	if err != nil {
		return "", status, fmt.Errorf("read fetched page's body: %w", err)
	}
	fetched := string(fetchBytes)
	if len(fetched) > conf.MaxContent {
		fetched = fetched[:conf.MaxContent]
	}
	messages = append(messages, Message{Role: "assistant", Content: content})
	messages = append(messages, Message{Role: "user", Content: "Fetched With Tool:\n" + fetched})
	final, err := chat(model, messages)
	if err != nil {
		return "", status, fmt.Errorf("second model call: %w", err)
	}
	return final, status, nil
}
