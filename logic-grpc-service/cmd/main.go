package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"

	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/eino"
	"logic-grpc-service/internal/minio"
	"logic-grpc-service/internal/qdrant"
	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/resume"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	dao.InitDB(&cfg.MySQL)
	minio.Init(&cfg.Minio)
	qdrant.Init(&cfg.Qdrant)
	eino.Init(ctx, cfg)

	// 确保 Qdrant 集合存在
	if err := qdrant.EnsureCollection(ctx); err != nil {
		log.Printf("警告: %v", err)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(50 * 1024 * 1024),
		grpc.MaxSendMsgSize(50 * 1024 * 1024),
	)

	// 注册所有服务
	pb.RegisterAuthServiceServer(grpcServer, &service.AuthServer{})
	pb.RegisterPositionServiceServer(grpcServer, &service.PositionServer{})
	pb.RegisterResumeServiceServer(grpcServer, &service.ResumeServer{})
	pb.RegisterApplicationServiceServer(grpcServer, &service.ApplicationServer{})
	pb.RegisterProfileServiceServer(grpcServer, &service.ProfileServer{})

	aiSrv := &service.AIServer{}
	pb.RegisterAIServiceServer(grpcServer, aiSrv)

	fmt.Println("Logic gRPC 服务启动在 :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
