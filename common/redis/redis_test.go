package redis

import "testing"

func TestGenerateKnowledgeBaseIndexName(t *testing.T) {
	got := GenerateKnowledgeBaseIndexName("alice")
	want := "rag_kb:alice:idx"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestGenerateKnowledgeBasePrefix(t *testing.T) {
	got := GenerateKnowledgeBasePrefix("alice")
	want := "rag_kb:alice:"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestExtractVectorDimension(t *testing.T) {
	info := []interface{}{
		"index_name", "rag_kb:alice:idx",
		"attributes", []interface{}{
			[]interface{}{
				"identifier", "vector",
				"attribute", "vector",
				"type", "VECTOR",
				"algorithm", "FLAT",
				"data_type", "FLOAT32",
				"dim", "4096",
				"distance_metric", "COSINE",
			},
		},
	}

	got, ok := extractVectorDimension(info)
	if !ok {
		t.Fatal("expected to find vector dimension")
	}
	if got != 4096 {
		t.Fatalf("got %d want %d", got, 4096)
	}
}

func TestExtractVectorDimensionMissing(t *testing.T) {
	info := []interface{}{"index_name", "rag_kb:alice:idx"}
	if _, ok := extractVectorDimension(info); ok {
		t.Fatal("expected dimension lookup to fail")
	}
}
