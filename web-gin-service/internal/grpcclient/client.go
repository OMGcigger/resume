package grpcclient

import (
	"log"

	"logic-grpc-service/resume"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	AuthClient        resume.AuthServiceClient
	PositionClient    resume.PositionServiceClient
	ResumeClient      resume.ResumeServiceClient
	ApplicationClient resume.ApplicationServiceClient
	ProfileClient     resume.ProfileServiceClient
	AIClient          resume.AIServiceClient
)

func Init(addr string) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(50*1024*1024), grpc.MaxCallSendMsgSize(50*1024*1024)),
	)
	if err != nil {
		log.Fatalf("连接 Logic 服务失败: %v", err)
	}

	AuthClient = resume.NewAuthServiceClient(conn)
	PositionClient = resume.NewPositionServiceClient(conn)
	ResumeClient = resume.NewResumeServiceClient(conn)
	ApplicationClient = resume.NewApplicationServiceClient(conn)
	ProfileClient = resume.NewProfileServiceClient(conn)
	AIClient = resume.NewAIServiceClient(conn)

	log.Println("Logic gRPC 客户端初始化成功")
}
