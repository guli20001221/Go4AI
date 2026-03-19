package rag

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/schema"
)

const (
	defaultChunkSize    = 800
	defaultChunkOverlap = 150
)

type TextChunk struct {
	ChunkIndex  int
	StartOffset int
	EndOffset   int
	Content     string
}

func SplitTextIntoChunks(text string, chunkSize int, overlap int) []TextChunk {
	if strings.TrimSpace(text) == "" {
		return nil
	}

	if chunkSize <= 0 {
		chunkSize = defaultChunkSize
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= chunkSize {
		overlap = defaultChunkOverlap
		if overlap >= chunkSize {
			overlap = 0
		}
	}

	runes := []rune(text)
	step := chunkSize - overlap
	chunks := make([]TextChunk, 0, (len(runes)/step)+1)

	for start, idx := 0, 0; start < len(runes); start, idx = start+step, idx+1 {
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}

		content := strings.TrimSpace(string(runes[start:end]))
		if content == "" {
			if end == len(runes) {
				break
			}
			continue
		}

		chunks = append(chunks, TextChunk{
			ChunkIndex:  idx,
			StartOffset: start,
			EndOffset:   end,
			Content:     content,
		})

		if end == len(runes) {
			break
		}
	}

	return chunks
}

func BuildChunkDocuments(docID string, fileName string, filePath string, chunks []TextChunk) []*schema.Document {
	docs := make([]*schema.Document, 0, len(chunks))
	for _, chunk := range chunks {
		chunkID := fmt.Sprintf("%s_chunk_%04d", docID, chunk.ChunkIndex)
		docs = append(docs, &schema.Document{
			ID:      chunkID,
			Content: chunk.Content,
			MetaData: map[string]any{
				"doc_id":       docID,
				"file_name":    fileName,
				"chunk_id":     chunkID,
				"chunk_index":  strconv.Itoa(chunk.ChunkIndex),
				"title":        fileName,
				"source":       filePath,
				"start_offset": strconv.Itoa(chunk.StartOffset),
				"end_offset":   strconv.Itoa(chunk.EndOffset),
			},
		})
	}
	return docs
}
