package rag

import "testing"

func TestBuildChunkDocuments_MetadataComplete(t *testing.T) {
	chunks := []TextChunk{
		{ChunkIndex: 0, Content: "alpha", StartOffset: 0, EndOffset: 5},
		{ChunkIndex: 1, Content: "beta", StartOffset: 4, EndOffset: 8},
	}

	docs := BuildChunkDocuments("doc-1", "note.md", "/tmp/note.md", chunks)
	if len(docs) != 2 {
		t.Fatalf("expected 2 docs, got %d", len(docs))
	}

	if docs[0].MetaData["doc_id"] != "doc-1" {
		t.Fatalf("expected doc_id metadata to be populated")
	}
	if docs[0].MetaData["file_name"] != "note.md" {
		t.Fatalf("expected file_name metadata to be populated")
	}
	if docs[0].MetaData["chunk_index"] != "0" {
		t.Fatalf("expected chunk_index metadata to be stored as string")
	}
	if docs[0].ID != "doc-1_chunk_0000" {
		t.Fatalf("unexpected document id %q", docs[0].ID)
	}
}
