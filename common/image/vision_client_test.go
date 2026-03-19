package image

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVisionRecognizerPredictFromBuffer(t *testing.T) {
	const modelName = "vision-model"
	const prompt = "describe image"
	imageBytes := []byte("fake-image-bytes")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("expected /chat/completions, got %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %q", got)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}

		var req chatCompletionRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatalf("unmarshal request: %v", err)
		}

		if req.Model != modelName {
			t.Fatalf("expected model %q, got %q", modelName, req.Model)
		}
		if len(req.Messages) != 1 {
			t.Fatalf("expected 1 message, got %d", len(req.Messages))
		}
		if len(req.Messages[0].Content) != 2 {
			t.Fatalf("expected 2 content blocks, got %d", len(req.Messages[0].Content))
		}
		if req.Messages[0].Content[0].Text != prompt {
			t.Fatalf("expected prompt %q, got %q", prompt, req.Messages[0].Content[0].Text)
		}

		imageURL := req.Messages[0].Content[1].ImageURL.URL
		if !strings.HasPrefix(imageURL, "data:image/jpeg;base64,") {
			t.Fatalf("expected data url, got %q", imageURL)
		}
		gotPayload := strings.TrimPrefix(imageURL, "data:image/jpeg;base64,")
		if gotPayload != base64.StdEncoding.EncodeToString(imageBytes) {
			t.Fatalf("unexpected image payload")
		}

		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"图中是一朵向日葵"}}]}`))
	}))
	defer server.Close()

	recognizer := NewVisionRecognizer(server.Client(), server.URL, modelName, "test-key", prompt)
	result, err := recognizer.PredictFromBuffer(context.Background(), imageBytes)
	if err != nil {
		t.Fatalf("PredictFromBuffer error: %v", err)
	}

	if result != "图中是一朵向日葵" {
		t.Fatalf("expected parsed response, got %q", result)
	}
}

func TestVisionRecognizerRejectsEmptyContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":""}}]}`))
	}))
	defer server.Close()

	recognizer := NewVisionRecognizer(server.Client(), server.URL, "vision-model", "test-key", "prompt")
	_, err := recognizer.PredictFromBuffer(context.Background(), []byte("image"))
	if err == nil {
		t.Fatal("expected error for empty content")
	}
}
