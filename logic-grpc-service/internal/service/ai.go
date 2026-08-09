package service

import (
	"context"
	"fmt"
	"io"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/eino"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/resume"

	"github.com/cloudwego/eino/schema"
)

type AIServer struct {
	pb.UnimplementedAIServiceServer
}

func (s *AIServer) Chat(ctx context.Context, req *pb.ChatReq) (*pb.ChatResp, error) {
	stats := collectStats()
	ragContext := buildRagContext(ctx, req.Question)

	messages, err := eino.ChatTemplate.Format(ctx, map[string]any{
		"role":        req.Role,
		"stats":       stats,
		"rag_context": ragContext,
	})
	if err != nil {
		return nil, fmt.Errorf("构建Prompt失败: %v", err)
	}
	messages = append(messages, &schema.Message{Role: schema.User, Content: req.Question})

	resp, err := eino.ChatModelClient.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("AI调用失败: %v", err)
	}

	dao.DB.Create(&model.ChatHistory{
		HrID:     req.UserId,
		Question: req.Question,
		Answer:   resp.Content,
	})

	return &pb.ChatResp{Answer: resp.Content}, nil
}

func (s *AIServer) ChatStream(req *pb.ChatReq, stream pb.AIService_ChatStreamServer) error {
	ctx := stream.Context()
	stats := collectStats()
	ragContext := buildRagContext(ctx, req.Question)

	messages, err := eino.ChatTemplate.Format(ctx, map[string]any{
		"role":        req.Role,
		"stats":       stats,
		"rag_context": ragContext,
	})
	if err != nil {
		return fmt.Errorf("构建Prompt失败: %v", err)
	}
	messages = append(messages, &schema.Message{Role: schema.User, Content: req.Question})

	chunkStream, err := eino.ChatModelClient.Stream(ctx, messages)
	if err != nil {
		return fmt.Errorf("AI流式调用失败: %v", err)
	}

	var fullAnswer string
	for {
		msg, err := chunkStream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		fullAnswer += msg.Content
		if err := stream.Send(&pb.ChatChunk{Content: msg.Content}); err != nil {
			return err
		}
	}

	dao.DB.Create(&model.ChatHistory{
		HrID:     req.UserId,
		Question: req.Question,
		Answer:   fullAnswer,
	})

	return nil
}

func (s *AIServer) LoadHistory(ctx context.Context, req *pb.LoadHistoryReq) (*pb.LoadHistoryResp, error) {
	var list []model.ChatHistory
	dao.DB.Where("hr_id = ?", req.UserId).Order("created_at ASC").Find(&list)

	var pbList []*pb.HistoryItem
	for _, h := range list {
		pbList = append(pbList, &pb.HistoryItem{
			Question:  h.Question,
			Answer:    h.Answer,
			CreatedAt: h.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return &pb.LoadHistoryResp{List: pbList}, nil
}

func buildRagContext(ctx context.Context, question string) string {
	docs, err := eino.Retriever.Retrieve(ctx, question)
	if err != nil || len(docs) == 0 {
		return "暂无匹配候选人"
	}
	var matches []string
	for i, doc := range docs {
		fileName, _ := doc.MetaData["file_name"].(string)
		matches = append(matches, fmt.Sprintf("【匹配%d】简历:%s\n内容:%s", i+1, fileName, doc.Content))
	}
	return fmt.Sprintf("共匹配 %d 份简历：\n%s", len(docs), fmt.Sprintf("%s", matches))
}

func collectStats() string {
	var totalPositions, openPositions, totalApps int64
	dao.DB.Model(&model.Position{}).Count(&totalPositions)
	dao.DB.Model(&model.Position{}).Where("status = ?", "open").Count(&openPositions)
	dao.DB.Model(&model.Application{}).Count(&totalApps)

	var posList []model.Position
	dao.DB.Order("created_at DESC").Find(&posList)

	result := fmt.Sprintf("岗位总数: %d, 开放中: %d, 投递总人次: %d\n", totalPositions, openPositions, totalApps)
	result += "岗位列表:\n"
	for _, p := range posList {
		result += fmt.Sprintf("  - [%s] %s\n    描述:%s\n    要求:%s\n    状态:%s\n",
			p.CreatedAt.Format("01-02"), p.Title, p.Description, p.Requirements, p.Status)
	}
	return result
}
