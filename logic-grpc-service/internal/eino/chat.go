package eino

import (
	"context"
	"log"

	"logic-grpc-service/internal/config"

	einoChat "github.com/cloudwego/eino-ext/components/model/openai"
)

var ChatModelClient *einoChat.ChatModel

func initChatModel(ctx context.Context, cfg *config.DeepSeekConfig) {
	var err error
	ChatModelClient, err = einoChat.NewChatModel(ctx, &einoChat.ChatModelConfig{
		BaseURL: cfg.BaseURL,
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
	})
	if err != nil {
		log.Fatalf("初始化 Eino ChatModel 失败: %v", err)
	}
	log.Println("Eino ChatModel 初始化成功")
}
