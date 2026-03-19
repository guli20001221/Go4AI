package rag

import (
	"strings"
	"testing"
)

func TestSplitTextIntoChunks_WithOverlap(t *testing.T) {
	text := strings.Repeat("abcdefghij", 120)

	chunks := SplitTextIntoChunks(text, 800, 150)
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(chunks))
	}

	prev := chunks[0].Content
	next := chunks[1].Content
	if len(prev) < 150 || len(next) < 150 {
		t.Fatalf("expected chunk length to preserve overlap window")
	}

	wantOverlap := prev[len(prev)-150:]
	gotPrefix := next[:150]
	if gotPrefix != wantOverlap {
		t.Fatalf("expected overlap prefix %q, got %q", wantOverlap, gotPrefix)
	}
}

func TestSplitTextIntoChunks_TrimsEmptyContent(t *testing.T) {
	chunks := SplitTextIntoChunks("   \n\t   ", 200, 20)
	if len(chunks) != 0 {
		t.Fatalf("expected no chunks for whitespace-only text, got %d", len(chunks))
	}
}
