package eino

import (
	"context"
	"log"

	"logic-grpc-service/internal/config"

	einoEmbed "github.com/cloudwego/eino-ext/components/embedding/openai"
)

var EmbedderClient *einoEmbed.Embedder

func initEmbedder(ctx context.Context, cfg *config.EmbedConfig) {
	var err error
	EmbedderClient, err = einoEmbed.NewEmbedder(ctx, &einoEmbed.EmbeddingConfig{
		BaseURL: cfg.BaseURL,
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
	})
	if err != nil {
		log.Fatalf("初始化 Eino Embedder 失败: %v", err)
	}
	log.Println("Eino Embedder 初始化成功")
}
