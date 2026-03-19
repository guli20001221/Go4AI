//go:build windows

package image

import (
	"strings"
	"testing"
)

func TestNewImageRecognizerWindowsFallback(t *testing.T) {
	recognizer, err := NewImageRecognizer("model.onnx", "labels.txt", 224, 224)
	if err == nil {
		t.Fatalf("expected Windows fallback error, got recognizer: %#v", recognizer)
	}
	if got := err.Error(); !strings.Contains(got, "windows") || !strings.Contains(got, "not supported") {
		t.Fatalf("expected clear Windows fallback error, got %q", got)
	}
}
