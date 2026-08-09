package eino

import (
	"context"
	"fmt"

	"logic-grpc-service/internal/qdrant"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

// ResumeRetriever 简历检索器：Embedding + Qdrant 搜索
// 实现 Eino 官方的 retriever.Retriever 接口
type ResumeRetriever struct {
	topK int
}

func NewResumeRetriever(topK int) *ResumeRetriever {
	if topK <= 0 {
		topK = 5
	}
	return &ResumeRetriever{topK: topK}
}

// Retrieve 实现 retriever.Retriever 接口
func (r *ResumeRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	// 1. 用 Eino Embedder 向量化查询
	vecs, err := EmbedderClient.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("向量化失败: %v", err)
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("向量化为空")
	}

	// 2. Qdrant 语义搜索
	results, err := qdrant.Search(ctx, vecs[0], r.topK)
	if err != nil {
		return nil, fmt.Errorf("Qdrant 搜索失败: %v", err)
	}

	// 3. 转为 Eino schema.Document
	docs := make([]*schema.Document, 0, len(results))
	for _, result := range results {
		payload := result.GetPayload()
		content := ""
		if rawText, ok := payload["raw_text"]; ok {
			content = rawText.GetStringValue()
		}
		fileName := ""
		if fn, ok := payload["file_name"]; ok {
			fileName = fn.GetStringValue()
		}

		docs = append(docs, &schema.Document{
			Content: content,
			MetaData: map[string]interface{}{
				"file_name":  fileName,
				"resume_id":  qdrant.IDToInt64(result.Id),
				"score":      result.Score,
			},
		})
	}
	return docs, nil
}
