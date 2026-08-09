package qdrant

import (
	"log"

	"logic-grpc-service/internal/config"

	qdrant "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	PointsClient      qdrant.PointsClient
	CollectionsClient qdrant.CollectionsClient
)

func Init(cfg *config.QdrantConfig) {
	conn, err := grpc.NewClient(cfg.Host+":"+cfg.Port,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("连接 Qdrant 失败: %v", err)
	}

	PointsClient = qdrant.NewPointsClient(conn)
	CollectionsClient = qdrant.NewCollectionsClient(conn)
	log.Println("Qdrant 连接成功")
}
