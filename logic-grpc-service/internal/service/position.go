package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/resume"
)

type PositionServer struct {
	pb.UnimplementedPositionServiceServer
}

func (s *PositionServer) CreatePosition(ctx context.Context, req *pb.CreatePositionReq) (*pb.CommonReply, error) {
	pos := model.Position{
		HrID:         req.HrId,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Status:       "open",
	}
	if err := dao.DB.Create(&pos).Error; err != nil {
		return nil, err
	}
	return &pb.CommonReply{Code: 0, Msg: "创建成功"}, nil
}

func (s *PositionServer) UpdatePosition(ctx context.Context, req *pb.UpdatePositionReq) (*pb.CommonReply, error) {
	var pos model.Position
	if err := dao.DB.First(&pos, req.PositionId).Error; err != nil {
		return nil, errors.New("岗位不存在")
	}
	if pos.HrID != req.HrId {
		return nil, errors.New("无权修改他人岗位")
	}
	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Requirements != "" {
		updates["requirements"] = req.Requirements
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if err := dao.DB.Model(&pos).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &pb.CommonReply{Code: 0, Msg: "更新成功"}, nil
}

func (s *PositionServer) DeletePosition(ctx context.Context, req *pb.DeletePositionReq) (*pb.CommonReply, error) {
	var pos model.Position
	if err := dao.DB.First(&pos, req.PositionId).Error; err != nil {
		return nil, errors.New("岗位不存在")
	}
	if pos.HrID != req.HrId {
		return nil, errors.New("无权删除他人岗位")
	}
	dao.DB.Delete(&pos)
	return &pb.CommonReply{Code: 0, Msg: "已下架"}, nil
}

func (s *PositionServer) ListPositions(ctx context.Context, req *pb.ListPositionsReq) (*pb.ListPositionsResp, error) {
	var list []model.Position
	var total int64
	query := dao.DB.Model(&model.Position{})
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	query.Count(&total)
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	query.Offset(int(offset)).Limit(int(req.PageSize)).Order("created_at DESC").Find(&list)

	var pbList []*pb.Position
	for _, p := range list {
		pbList = append(pbList, &pb.Position{
			Id:           p.ID,
			HrId:         p.HrID,
			Title:        p.Title,
			Description:  p.Description,
			Requirements: p.Requirements,
			Status:       p.Status,
			CreatedAt:    p.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return &pb.ListPositionsResp{List: pbList, Total: total}, nil
}

func (s *PositionServer) GetPosition(ctx context.Context, req *pb.GetPositionReq) (*pb.Position, error) {
	var pos model.Position
	if err := dao.DB.First(&pos, req.PositionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("岗位不存在")
		}
		return nil, err
	}
	return &pb.Position{
		Id:           pos.ID,
		HrId:         pos.HrID,
		Title:        pos.Title,
		Description:  pos.Description,
		Requirements: pos.Requirements,
		Status:       pos.Status,
		CreatedAt:    pos.CreatedAt.Format("2006-01-02 15:04"),
	}, nil
}

func (s *PositionServer) ListMyPositions(ctx context.Context, req *pb.ListPositionsReq) (*pb.ListPositionsResp, error) {
	var list []model.Position
	var total int64
	// 从 context 或 token 拿不到 hr_id，这里用 page 和 pageSize 传也行
	// 实际应该从 JWT 中解析，后续改进
	query := dao.DB.Model(&model.Position{})
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	query.Count(&total)
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	query.Offset(int(offset)).Limit(int(req.PageSize)).Order("created_at DESC").Find(&list)

	var pbList []*pb.Position
	for _, p := range list {
		pbList = append(pbList, &pb.Position{
			Id:           p.ID,
			HrId:         p.HrID,
			Title:        p.Title,
			Description:  p.Description,
			Requirements: p.Requirements,
			Status:       p.Status,
			CreatedAt:    p.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return &pb.ListPositionsResp{List: pbList, Total: total}, nil
}
