package rag

import (
	"GopherAI/common/redis"
	redisPkg "GopherAI/common/redis"
	"GopherAI/config"
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	embeddingArk "github.com/cloudwego/eino-ext/components/embedding/ark"
	redisIndexer "github.com/cloudwego/eino-ext/components/indexer/redis"
	redisRetriever "github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
	redisCli "github.com/redis/go-redis/v9"
)

type RAGIndexer struct {
	embedding embedding.Embedder
	indexer   *redisIndexer.Indexer
	username  string
	docID     string
	fileName  string
}

type RAGQuery struct {
	embedding embedding.Embedder
	retriever retriever.Retriever
}

func NewRAGIndexer(username, docID, fileName, embeddingModel string) (*RAGIndexer, error) {
	ctx := context.Background()
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("ARK_API_KEY")
	}
	conf := config.GetConfig()

	embedder, err := embeddingArk.NewEmbedder(ctx, &embeddingArk.EmbeddingConfig{
		BaseURL: conf.RagModelConfig.RagBaseUrl,
		APIKey:  apiKey,
		Model:   embeddingModel,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create embedder: %w", err)
	}

	if err := redisPkg.InitRedisIndex(ctx, username, conf.RagModelConfig.RagDimension); err != nil {
		return nil, fmt.Errorf("failed to init redis index: %w", err)
	}

	indexerConfig := &redisIndexer.IndexerConfig{
		Client:    redisPkg.Rdb,
		KeyPrefix: redis.GenerateKnowledgeBasePrefix(username),
		BatchSize: 10,
		DocumentToHashes: func(ctx context.Context, doc *schema.Document) (*redisIndexer.Hashes, error) {
			return &redisIndexer.Hashes{
				Key: doc.ID,
				Field2Value: map[string]redisIndexer.FieldValue{
					"content":      {Value: doc.Content, EmbedKey: "vector"},
					"file_name":    {Value: metaString(doc.MetaData, "file_name")},
					"doc_id":       {Value: metaString(doc.MetaData, "doc_id")},
					"chunk_id":     {Value: metaString(doc.MetaData, "chunk_id")},
					"chunk_index":  {Value: metaString(doc.MetaData, "chunk_index")},
					"title":        {Value: metaString(doc.MetaData, "title")},
					"source":       {Value: metaString(doc.MetaData, "source")},
					"start_offset": {Value: metaString(doc.MetaData, "start_offset")},
					"end_offset":   {Value: metaString(doc.MetaData, "end_offset")},
				},
			}, nil
		},
	}
	indexerConfig.Embedding = embedder

	idx, err := redisIndexer.NewIndexer(ctx, indexerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexer: %w", err)
	}

	return &RAGIndexer{
		embedding: embedder,
		indexer:   idx,
		username:  username,
		docID:     docID,
		fileName:  fileName,
	}, nil
}

func (r *RAGIndexer) IndexFile(ctx context.Context, filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	cfg := config.GetConfig().RagModelConfig
	chunks := SplitTextIntoChunks(string(content), cfg.ChunkSize, cfg.ChunkOverlap)
	docs := BuildChunkDocuments(r.docID, r.fileName, filePath, chunks)
	if len(docs) == 0 {
		return fmt.Errorf("no chunk documents created for %s", filePath)
	}

	if _, err := r.indexer.Store(ctx, docs); err != nil {
		return fmt.Errorf("failed to store document: %w", err)
	}

	return nil
}

func NewRAGQuery(ctx context.Context, username string) (*RAGQuery, error) {
	cfg := config.GetConfig()
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("ARK_API_KEY")
	}

	embedder, err := embeddingArk.NewEmbedder(ctx, &embeddingArk.EmbeddingConfig{
		BaseURL: cfg.RagModelConfig.RagBaseUrl,
		APIKey:  apiKey,
		Model:   cfg.RagModelConfig.RagEmbeddingModel,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create embedder: %w", err)
	}

	retrieverConfig := &redisRetriever.RetrieverConfig{
		Client:  redisPkg.Rdb,
		Index:   redis.GenerateKnowledgeBaseIndexName(username),
		Dialect: 2,
		ReturnFields: []string{
			"content",
			"file_name",
			"doc_id",
			"chunk_id",
			"chunk_index",
			"title",
			"source",
			"start_offset",
			"end_offset",
			"distance",
		},
		TopK:        expandedTopK(cfg.RagModelConfig.RetrieveTopK),
		VectorField: "vector",
		DocumentConverter: func(ctx context.Context, doc redisCli.Document) (*schema.Document, error) {
			resp := &schema.Document{
				ID:       doc.ID,
				Content:  "",
				MetaData: map[string]any{},
			}
			for field, val := range doc.Fields {
				if field == "content" {
					resp.Content = val
					continue
				}
				resp.MetaData[field] = val
			}
			return resp, nil
		},
	}
	retrieverConfig.Embedding = embedder

	rtr, err := redisRetriever.NewRetriever(ctx, retrieverConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create retriever: %w", err)
	}

	return &RAGQuery{
		embedding: embedder,
		retriever: rtr,
	}, nil
}

func (r *RAGQuery) RetrieveDocuments(ctx context.Context, query string) ([]*schema.Document, error) {
	docs, err := r.retriever.Retrieve(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve documents: %w", err)
	}

	cfg := config.GetConfig().RagModelConfig
	return FilterRelevantDocuments(query, docs, cfg.SimilarityThreshold, cfg.RetrieveTopK), nil
}

func FilterRelevantDocuments(query string, docs []*schema.Document, threshold float64, limit int) []*schema.Document {
	type scoredDoc struct {
		doc      *schema.Document
		distance float64
		hasScore bool
		textScore int
	}

	scored := make([]scoredDoc, 0, len(docs))
	seen := make(map[string]struct{}, len(docs))
	for _, doc := range docs {
		distance, hasScore := parseDistance(doc)
		if hasScore && threshold > 0 && distance > threshold {
			continue
		}
		key := dedupeKey(doc)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		scored = append(scored, scoredDoc{
			doc:      doc,
			distance: distance,
			hasScore: hasScore,
			textScore: lexicalScore(query, doc),
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].textScore != scored[j].textScore {
			return scored[i].textScore > scored[j].textScore
		}
		if scored[i].hasScore != scored[j].hasScore {
			return scored[i].hasScore
		}
		return scored[i].distance < scored[j].distance
	})

	if limit > 0 && len(scored) > limit {
		scored = scored[:limit]
	}

	filtered := make([]*schema.Document, 0, len(scored))
	for _, item := range scored {
		filtered = append(filtered, item.doc)
	}
	return filtered
}

func expandedTopK(limit int) int {
	if limit <= 0 {
		return 100
	}
	if limit < 20 {
		return 100
	}
	if limit*10 > 100 {
		return limit * 10
	}
	return 100
}

func dedupeKey(doc *schema.Document) string {
	fileName := metaString(doc.MetaData, "file_name")
	chunkIndex := metaString(doc.MetaData, "chunk_index")
	content := strings.TrimSpace(doc.Content)
	if len(content) > 120 {
		content = content[:120]
	}
	return fmt.Sprintf("%s|%s|%s", fileName, chunkIndex, content)
}

func lexicalScore(query string, doc *schema.Document) int {
	normalizedQuery := normalizeText(query)
	if normalizedQuery == "" {
		return 0
	}

	target := normalizeText(strings.Join([]string{
		doc.Content,
		metaString(doc.MetaData, "title"),
		metaString(doc.MetaData, "file_name"),
	}, " "))

	score := 0
	for _, token := range extractQueryTokens(normalizedQuery) {
		if token == "" {
			continue
		}
		if strings.Contains(target, token) {
			score += len([]rune(token))
		}
	}
	return score
}

func extractQueryTokens(query string) []string {
	tokens := []string{query}

	runes := []rune(query)
	for size := 2; size <= 4; size++ {
		if len(runes) < size {
			break
		}
		for i := 0; i <= len(runes)-size; i++ {
			token := string(runes[i : i+size])
			if strings.TrimSpace(token) == "" {
				continue
			}
			tokens = append(tokens, token)
		}
	}

	asciiParts := strings.FieldsFunc(query, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
	})
	tokens = append(tokens, asciiParts...)

	return uniqueStrings(tokens)
}

func uniqueStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func normalizeText(input string) string {
	replacer := strings.NewReplacer(
		"\n", " ",
		"\r", " ",
		"\t", " ",
		"：", ":",
		"，", ",",
		"。", ".",
		"（", "(",
		"）", ")",
	)
	return strings.ToLower(replacer.Replace(strings.TrimSpace(input)))
}

func BuildRAGPrompt(query string, docs []*schema.Document) string {
	if len(docs) == 0 {
		return BuildNoAnswerResponse(query)
	}

	var contextText strings.Builder
	for _, doc := range docs {
		contextText.WriteString(buildCitation(doc))
		contextText.WriteString(" ")
		contextText.WriteString(doc.Content)
		contextText.WriteString("\n\n")
	}

	return fmt.Sprintf("你是一个严格基于知识库的问答助手，只基于参考文档回答。如果参考文档不足以回答问题，请明确说明“知识库中没有足够信息”，不要编造答案。引用格式请沿用文档片段前的标记。\n参考文档：\n%s用户问题：%s\n\n请给出准确、简洁、可追溯的回答。", contextText.String(), query)
}

func BuildNoAnswerResponse(query string) string {
	return fmt.Sprintf("当前知识库中没有找到与“%s”直接相关的有效信息。请补充文档内容或调整提问方式。", query)
}

func buildCitation(doc *schema.Document) string {
	fileName := metaString(doc.MetaData, "file_name")
	if fileName == "" {
		fileName = "unknown"
	}
	chunkIndex := metaString(doc.MetaData, "chunk_index")
	if chunkIndex == "" {
		chunkIndex = "?"
	}
	return fmt.Sprintf("[%s#%s]", fileName, chunkIndex)
}

func parseDistance(doc *schema.Document) (float64, bool) {
	raw := metaString(doc.MetaData, "distance")
	if raw == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, ok := meta[key]
	if !ok {
		return ""
	}
	return fmt.Sprint(value)
}

func BuildGroundedPrompt(query string, docs []*schema.Document) string {
	if len(docs) == 0 {
		return BuildGroundedNoAnswerResponse(query)
	}

	var contextText strings.Builder
	for _, doc := range docs {
		contextText.WriteString(buildCitation(doc))
		contextText.WriteString(" ")
		contextText.WriteString(doc.Content)
		contextText.WriteString("\n\n")
	}

	return fmt.Sprintf(
		"你是一个严格基于知识库的问答助手，只能依据参考文档回答问题。"+
			"如果参考文档不足以回答问题，请明确说明“知识库中没有足够信息”，不要编造答案。"+
			"回答时请沿用文档片段前的引用标记。\n\n参考文档：\n%s用户问题：%s\n\n请给出准确、简洁、可追溯的回答。",
		contextText.String(),
		query,
	)
}

func BuildGroundedNoAnswerResponse(query string) string {
	return fmt.Sprintf("当前知识库中没有找到与“%s”直接相关的有效信息。请补充文档内容或调整提问方式。", query)
}
