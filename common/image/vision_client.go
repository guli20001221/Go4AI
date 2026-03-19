package image

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultVisionPrompt = "请识别这张图片的主要内容，并用简洁中文回答。若图片中包含清晰文字，请一并提取关键信息。"

type VisionRecognizer struct {
	httpClient *http.Client
	baseURL    string
	model      string
	apiKey     string
	prompt     string
}

type chatCompletionRequest struct {
	Model    string                  `json:"model"`
	Messages []chatCompletionMessage `json:"messages"`
}

type chatCompletionMessage struct {
	Role    string                 `json:"role"`
	Content []chatCompletionPart   `json:"content"`
}

type chatCompletionPart struct {
	Type     string                  `json:"type"`
	Text     string                  `json:"text,omitempty"`
	ImageURL *chatCompletionImageURL `json:"image_url,omitempty"`
}

type chatCompletionImageURL struct {
	URL string `json:"url"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func NewVisionRecognizer(httpClient *http.Client, baseURL, modelName, apiKey, prompt string) *VisionRecognizer {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	if prompt == "" {
		prompt = defaultVisionPrompt
	}
	return &VisionRecognizer{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      modelName,
		apiKey:     apiKey,
		prompt:     prompt,
	}
}

func NewVisionRecognizerFromEnv() (*VisionRecognizer, error) {
	baseURL := os.Getenv("VISION_BASE_URL")
	if baseURL == "" {
		baseURL = os.Getenv("OPENAI_BASE_URL")
	}
	modelName := os.Getenv("VISION_MODEL_NAME")
	if modelName == "" {
		modelName = os.Getenv("OPENAI_MODEL_NAME")
	}
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("ARK_API_KEY")
	}
	prompt := os.Getenv("VISION_PROMPT")

	if baseURL == "" {
		return nil, fmt.Errorf("vision base URL is not configured")
	}
	if modelName == "" {
		return nil, fmt.Errorf("vision model is not configured")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("vision API key is not configured")
	}

	return NewVisionRecognizer(nil, baseURL, modelName, apiKey, prompt), nil
}

func (r *VisionRecognizer) PredictFromBuffer(ctx context.Context, imageBytes []byte) (string, error) {
	if len(imageBytes) == 0 {
		return "", fmt.Errorf("image payload is empty")
	}

	mimeType := http.DetectContentType(imageBytes)
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = "image/jpeg"
	}

	payload := chatCompletionRequest{
		Model: r.model,
		Messages: []chatCompletionMessage{
			{
				Role: "user",
				Content: []chatCompletionPart{
					{
						Type: "text",
						Text: r.prompt,
					},
					{
						Type: "image_url",
						ImageURL: &chatCompletionImageURL{
							URL: fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(imageBytes)),
						},
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal vision request failed: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create vision request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send vision request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read vision response failed: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("vision request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("decode vision response failed: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("vision model error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("vision model returned no choices")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("vision model returned empty content")
	}

	return content, nil
}
