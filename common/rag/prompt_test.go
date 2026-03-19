package rag

import (
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestBuildGroundedPrompt_IncludesCitations(t *testing.T) {
	docs := []*schema.Document{
		{
			Content: "Redis uses vector search.",
			MetaData: map[string]any{
				"file_name":   "redis.md",
				"chunk_index": "3",
			},
		},
	}

	prompt := BuildGroundedPrompt("How does retrieval work?", docs)
	if !strings.Contains(prompt, "[redis.md#3]") {
		t.Fatalf("expected prompt to include chunk citation, got %q", prompt)
	}
	if !strings.Contains(prompt, "只能依据参考文档回答问题") {
		t.Fatalf("expected grounding instruction in prompt")
	}
}

func TestFilterRelevantDocuments_AppliesThresholdAndLimit(t *testing.T) {
	docs := []*schema.Document{
		{Content: "strong", MetaData: map[string]any{"distance": "0.11"}},
		{Content: "weak", MetaData: map[string]any{"distance": "0.68"}},
		{Content: "medium", MetaData: map[string]any{"distance": "0.21"}},
	}

	filtered := FilterRelevantDocuments("retrieval query", docs, 0.35, 2)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 filtered docs, got %d", len(filtered))
	}
	if filtered[0].Content != "strong" || filtered[1].Content != "medium" {
		t.Fatalf("unexpected filtered ordering/content: %#v", filtered)
	}
}

func TestBuildGroundedNoAnswerResponse_MentionsKnowledgeBaseMiss(t *testing.T) {
	msg := BuildGroundedNoAnswerResponse("How does retrieval work?")
	if !strings.Contains(msg, "知识库") {
		t.Fatalf("expected grounded no-answer message to mention knowledge base")
	}
	if !strings.Contains(msg, "How does retrieval work?") {
		t.Fatalf("expected original query to be echoed for context")
	}
}
