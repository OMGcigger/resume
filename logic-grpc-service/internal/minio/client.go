package minio

import (
	"context"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"logic-grpc-service/internal/config"
)

var Client *minio.Client

const ResumeBucket = "resumes"

func Init(cfg *config.MinioConfig) {
	var err error
	Client, err = minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		log.Fatalf("连接 Minio 失败: %v", err)
	}

	// 自动创建桶
	ctx := context.Background()
	exists, _ := Client.BucketExists(ctx, ResumeBucket)
	if !exists {
		if err := Client.MakeBucket(ctx, ResumeBucket, minio.MakeBucketOptions{}); err != nil {
			log.Fatalf("创建 Minio 桶失败: %v", err)
		}
		log.Println("Minio 桶 resumes 创建成功")
	}
	log.Println("Minio 连接成功")
}
