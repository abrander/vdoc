package vdoc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// DefaultOpenAIBaseURL is the default base URL for the OpenAI API.
// It can be used as a default value when creating an OpenAI
// embeddings function, but you can specify a different URL if
// needed (e.g. for enterprise or self-hosted deployments).
const DefaultOpenAIBaseURL = "https://api.openai.com/v1"

// DefaultOpenAiModel is the default model name for generating
// embeddings using the OpenAI API. It can be used as a default
// value when creating an OpenAI embeddings function, but you can
// specify a different model if needed (e.g. if you want to use a
// newer or more powerful model for better embeddings).
const DefaultOpenAiModel = "text-embedding-3-small"

// NewOpenAIEmbeddings creates an EmbeddingsFunc that uses the
// OpenAI API to generate embeddings for text. You must provide
// your OpenAI API key and the name of the model you want to use
// for generating embeddings (e.g. "text-embedding-3-small").
func NewOpenAIEmbeddings(apiKey string, model string) EmbeddingsFunc {
	return NewOpenAICompatibleEmbeddingsFunc(DefaultOpenAIBaseURL, apiKey, model, "")
}

// NewOpenAICompatibleEmbeddingsFunc creates an EmbeddingsFunc that
// uses an OpenAI compatible API to generate embeddings for text.
func NewOpenAICompatibleEmbeddingsFunc(baseUrl string, apiKey string, model string, prefix string) EmbeddingsFunc {
	return func(text string) ([]float32, error) {
		// Create a context with a timeout for the request. This is important to
		// prevent hanging requests if the OpenAI API is slow or unresponsive.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		payload := struct {
			Input string `json:"input"`
			Model string `json:"model"`
		}{
			Input: prefix + text,
			Model: model,
		}

		body, _ := json.Marshal(payload)

		req, err := http.NewRequestWithContext(ctx, "POST", baseUrl+"/embeddings", bytes.NewBuffer(body))
		if err != nil {
			return nil, fmt.Errorf("couldn't create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")

		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("http request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		}

		var result struct {
			Data []struct {
				Embedding []float32 `json:"embedding"`
			} `json:"data"`
		}

		err = json.NewDecoder(resp.Body).Decode(&result)
		if err != nil {
			return nil, fmt.Errorf("couldn't decode response: %w", err)
		}

		if len(result.Data) == 0 {
			return nil, fmt.Errorf("no embeddings returned")
		}

		return result.Data[0].Embedding, nil
	}
}
