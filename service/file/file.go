package file

import (
	redisPkg "GopherAI/common/redis"
	"GopherAI/common/rag"
	"GopherAI/config"
	"GopherAI/utils"
	"context"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type KnowledgeBaseFile struct {
	FileName    string `json:"file_name"`
	UploadCount int    `json:"upload_count"`
	ChunkCount  int    `json:"chunk_count"`
}

type knowledgeBaseEntry struct {
	RedisKey string
	DocID    string
	FileName string
}

func UploadRagFile(username string, file *multipart.FileHeader) (string, error) {
	if err := utils.ValidateFile(file); err != nil {
		return "", err
	}

	baseDir := config.GetConfig().RagModelConfig.RagDocDir
	if baseDir == "" {
		baseDir = "uploads"
	}
	userDir := filepath.Join(baseDir, username)
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return "", err
	}

	ctx := context.Background()
	existingEntries, err := scanKnowledgeBaseEntries(ctx, username)
	if err != nil {
		return "", err
	}

	docID := utils.GenerateUUID()
	ext := filepath.Ext(file.Filename)
	storedFileName := docID + ext
	filePath := filepath.Join(userDir, storedFileName)

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	indexer, err := rag.NewRAGIndexer(username, docID, file.Filename, config.GetConfig().RagModelConfig.RagEmbeddingModel)
	if err != nil {
		_ = os.Remove(filePath)
		return "", err
	}

	if err := indexer.IndexFile(ctx, filePath); err != nil {
		log.Printf("Failed to index file: %v", err)
		_ = os.Remove(filePath)
		return "", err
	}

	if err := deleteKnowledgeBaseEntries(ctx, userDir, matchKnowledgeBaseEntries(existingEntries, file.Filename, "")); err != nil {
		log.Printf("Failed to replace previous knowledge-base file versions: %v", err)
	}

	return filePath, nil
}

func ListKnowledgeBaseFiles(username string) ([]KnowledgeBaseFile, error) {
	ctx := context.Background()
	entries, err := scanKnowledgeBaseEntries(ctx, username)
	if err != nil {
		return nil, err
	}

	return aggregateKnowledgeBaseFiles(entries), nil
}

func DeleteKnowledgeBaseFile(username string, fileName string) error {
	ctx := context.Background()
	entries, err := scanKnowledgeBaseEntries(ctx, username)
	if err != nil {
		return err
	}

	baseDir := config.GetConfig().RagModelConfig.RagDocDir
	if baseDir == "" {
		baseDir = "uploads"
	}
	userDir := filepath.Join(baseDir, username)

	return deleteKnowledgeBaseEntries(ctx, userDir, matchKnowledgeBaseEntries(entries, fileName, ""))
}

func aggregateKnowledgeBaseFiles(entries []knowledgeBaseEntry) []KnowledgeBaseFile {
	type aggregate struct {
		file       KnowledgeBaseFile
		docIDsSeen map[string]struct{}
	}

	grouped := make(map[string]*aggregate)
	for _, entry := range entries {
		fileName := entry.FileName
		if fileName == "" {
			continue
		}

		current, ok := grouped[fileName]
		if !ok {
			current = &aggregate{
				file: KnowledgeBaseFile{
					FileName: fileName,
				},
				docIDsSeen: map[string]struct{}{},
			}
			grouped[fileName] = current
		}

		current.file.ChunkCount++
		if entry.DocID != "" {
			if _, exists := current.docIDsSeen[entry.DocID]; !exists {
				current.docIDsSeen[entry.DocID] = struct{}{}
				current.file.UploadCount++
			}
		}
	}

	files := make([]KnowledgeBaseFile, 0, len(grouped))
	for _, current := range grouped {
		if current.file.UploadCount == 0 {
			current.file.UploadCount = 1
		}
		files = append(files, current.file)
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].FileName < files[j].FileName
	})

	return files
}

func stringifyRedisValue(value any) string {
	if value == nil {
		return ""
	}
	switch actual := value.(type) {
	case string:
		return actual
	case []byte:
		return string(actual)
	default:
		return ""
	}
}

func scanKnowledgeBaseEntries(ctx context.Context, username string) ([]knowledgeBaseEntry, error) {
	prefix := redisPkg.GenerateKnowledgeBasePrefix(username)
	iter := redisPkg.Rdb.Scan(ctx, 0, prefix+"*", 0).Iterator()

	entries := make([]knowledgeBaseEntry, 0)
	for iter.Next(ctx) {
		values, err := redisPkg.Rdb.HMGet(ctx, iter.Val(), "doc_id", "file_name").Result()
		if err != nil {
			return nil, err
		}
		if len(values) < 2 {
			continue
		}
		entries = append(entries, knowledgeBaseEntry{
			RedisKey: iter.Val(),
			DocID:    stringifyRedisValue(values[0]),
			FileName: stringifyRedisValue(values[1]),
		})
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func matchKnowledgeBaseEntries(entries []knowledgeBaseEntry, fileName string, excludeDocID string) []knowledgeBaseEntry {
	matched := make([]knowledgeBaseEntry, 0)
	for _, entry := range entries {
		if entry.FileName != fileName {
			continue
		}
		if excludeDocID != "" && entry.DocID == excludeDocID {
			continue
		}
		matched = append(matched, entry)
	}
	return matched
}

func deleteKnowledgeBaseEntries(ctx context.Context, userDir string, entries []knowledgeBaseEntry) error {
	if len(entries) == 0 {
		return nil
	}

	keys := make([]string, 0, len(entries))
	docIDs := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.RedisKey != "" {
			keys = append(keys, entry.RedisKey)
		}
		if entry.DocID != "" {
			docIDs[entry.DocID] = struct{}{}
		}
	}

	if len(keys) > 0 {
		if err := redisPkg.Rdb.Del(ctx, keys...).Err(); err != nil {
			return err
		}
	}

	return removeStoredFilesByDocIDs(userDir, docIDs)
}

func removeStoredFilesByDocIDs(userDir string, docIDs map[string]struct{}) error {
	if len(docIDs) == 0 {
		return nil
	}

	items, err := os.ReadDir(userDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, item := range items {
		if item.IsDir() {
			continue
		}
		name := item.Name()
		base := strings.TrimSuffix(name, filepath.Ext(name))
		if _, ok := docIDs[base]; !ok {
			continue
		}
		if err := os.Remove(filepath.Join(userDir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
