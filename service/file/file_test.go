package file

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAggregateKnowledgeBaseFiles(t *testing.T) {
	entries := []knowledgeBaseEntry{
		{DocID: "doc-1", FileName: "alpha.md"},
		{DocID: "doc-1", FileName: "alpha.md"},
		{DocID: "doc-2", FileName: "alpha.md"},
		{DocID: "doc-3", FileName: "beta.txt"},
		{DocID: "", FileName: ""},
	}

	files := aggregateKnowledgeBaseFiles(entries)

	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}

	if files[0].FileName != "alpha.md" {
		t.Fatalf("expected first file alpha.md, got %s", files[0].FileName)
	}
	if files[0].UploadCount != 2 {
		t.Fatalf("expected alpha.md upload count 2, got %d", files[0].UploadCount)
	}
	if files[0].ChunkCount != 3 {
		t.Fatalf("expected alpha.md chunk count 3, got %d", files[0].ChunkCount)
	}

	if files[1].FileName != "beta.txt" {
		t.Fatalf("expected second file beta.txt, got %s", files[1].FileName)
	}
	if files[1].UploadCount != 1 {
		t.Fatalf("expected beta.txt upload count 1, got %d", files[1].UploadCount)
	}
	if files[1].ChunkCount != 1 {
		t.Fatalf("expected beta.txt chunk count 1, got %d", files[1].ChunkCount)
	}
}

func TestMatchKnowledgeBaseEntriesByFileName(t *testing.T) {
	entries := []knowledgeBaseEntry{
		{RedisKey: "k1", DocID: "doc-1", FileName: "alpha.md"},
		{RedisKey: "k2", DocID: "doc-2", FileName: "beta.txt"},
		{RedisKey: "k3", DocID: "doc-3", FileName: "alpha.md"},
	}

	matched := matchKnowledgeBaseEntries(entries, "alpha.md", "")
	if len(matched) != 2 {
		t.Fatalf("expected 2 matched entries, got %d", len(matched))
	}

	matched = matchKnowledgeBaseEntries(entries, "alpha.md", "doc-3")
	if len(matched) != 1 || matched[0].DocID != "doc-1" {
		t.Fatalf("unexpected filtered entries: %#v", matched)
	}
}

func TestRemoveStoredFilesByDocIDs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc-1.md"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "doc-2.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keep.md"), []byte("c"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := removeStoredFilesByDocIDs(dir, map[string]struct{}{
		"doc-1": {},
		"doc-2": {},
	}); err != nil {
		t.Fatalf("remove stored files failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "doc-1.md")); !os.IsNotExist(err) {
		t.Fatalf("expected doc-1.md to be removed, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "doc-2.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected doc-2.txt to be removed, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "keep.md")); err != nil {
		t.Fatalf("expected keep.md to remain, err=%v", err)
	}
}
