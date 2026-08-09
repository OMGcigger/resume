package eino

import (
	"context"

	"logic-grpc-service/internal/config"
)

var Retriever *ResumeRetriever

func Init(ctx context.Context, cfg *config.Config) {
	initChatModel(ctx, &cfg.DeepSeek)
	initEmbedder(ctx, &cfg.Embed)
	initTemplate()
	Retriever = NewResumeRetriever(5)
}
