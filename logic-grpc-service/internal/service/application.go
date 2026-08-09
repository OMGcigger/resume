package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/resume"
)

type ApplicationServer struct {
	pb.UnimplementedApplicationServiceServer
}

func (s *ApplicationServer) Apply(ctx context.Context, req *pb.ApplyReq) (*pb.CommonReply, error) {
	// 校验是否完善了个人资料
	var profile model.CandidateProfile
	if err := dao.DB.Where("user_id = ?", req.UserId).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("请先完善个人资料")
		}
		return nil, err
	}
	// 校验是否上传了简历
	var resumeCount int64
	dao.DB.Model(&model.Resume{}).Where("user_id = ?", req.UserId).Count(&resumeCount)
	if resumeCount == 0 {
		return nil, errors.New("请先上传简历")
	}
	// 校验岗位是否存在且开放
	var pos model.Position
	if err := dao.DB.First(&pos, req.PositionId).Error; err != nil {
		return nil, errors.New("岗位不存在")
	}
	if pos.Status != "open" {
		return nil, errors.New("该岗位已关闭")
	}
	// 防止重复投递
	var exist model.Application
	if err := dao.DB.Where("user_id = ? AND position_id = ?", req.UserId, req.PositionId).First(&exist).Error; err == nil {
		return nil, errors.New("您已投递过该岗位")
	}

	app := model.Application{
		PositionID: req.PositionId,
		UserID:     req.UserId,
		ResumeID:   req.ResumeId,
		Status:     "pending",
	}
	if err := dao.DB.Create(&app).Error; err != nil {
		return nil, err
	}
	return &pb.CommonReply{Code: 0, Msg: "投递成功"}, nil
}

func (s *ApplicationServer) ListAppByPosition(ctx context.Context, req *pb.ListAppByPositionReq) (*pb.ListAppByPositionResp, error) {
	var list []model.Application
	var total int64
	query := dao.DB.Model(&model.Application{}).Where("position_id = ?", req.PositionId)
	query.Count(&total)
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	query.Offset(int(offset)).Limit(int(req.PageSize)).Order("created_at DESC").Find(&list)

	var pbList []*pb.Application
	for _, a := range list {
		var profile model.CandidateProfile
		dao.DB.Where("user_id = ?", a.UserID).First(&profile)

		var resume model.Resume
		dao.DB.First(&resume, a.ResumeID)

		var pos model.Position
		dao.DB.First(&pos, a.PositionID)

		pbList = append(pbList, &pb.Application{
			Id:              a.ID,
			PositionId:      a.PositionID,
			UserId:          a.UserID,
			ResumeId:        a.ResumeID,
			Status:          a.Status,
			CreatedAt:       a.CreatedAt.Format("2006-01-02 15:04"),
			CandidateName:   profile.Name,
			CandidatePhone:  profile.Phone,
			ResumeFileName:  resume.FileName,
			ResumeFileType:  resume.FileType,
			PositionTitle:   pos.Title,
		})
	}
	return &pb.ListAppByPositionResp{List: pbList, Total: total}, nil
}

func (s *ApplicationServer) ListMyApplications(ctx context.Context, req *pb.ListMyAppReq) (*pb.ListMyAppResp, error) {
	var list []model.Application
	dao.DB.Where("user_id = ?", req.UserId).Order("created_at DESC").Find(&list)

	var pbList []*pb.Application
	for _, a := range list {
		var pos model.Position
		dao.DB.First(&pos, a.PositionID)

		pbList = append(pbList, &pb.Application{
			Id:            a.ID,
			PositionId:    a.PositionID,
			UserId:        a.UserID,
			ResumeId:      a.ResumeID,
			Status:        a.Status,
			CreatedAt:     a.CreatedAt.Format("2006-01-02 15:04"),
			PositionTitle: pos.Title,
		})
	}
	return &pb.ListMyAppResp{List: pbList}, nil
}

func (s *ApplicationServer) Withdraw(ctx context.Context, req *pb.WithdrawReq) (*pb.CommonReply, error) {
	result := dao.DB.Where("id = ? AND user_id = ?", req.ApplicationId, req.UserId).Delete(&model.Application{})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("投递记录不存在或无权操作")
	}
	return &pb.CommonReply{Code: 0, Msg: "已取消投递"}, nil
}

func (s *ApplicationServer) UpdateStatus(ctx context.Context, req *pb.UpdateAppStatusReq) (*pb.CommonReply, error) {
	if req.Status != "approved" && req.Status != "rejected" {
		return nil, errors.New("状态只能是 approved 或 rejected")
	}
	result := dao.DB.Model(&model.Application{}).Where("id = ?", req.ApplicationId).Update("status", req.Status)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("投递记录不存在")
	}
	label := "已通过"
	if req.Status == "rejected" {
		label = "已拒绝"
	}
	return &pb.CommonReply{Code: 0, Msg: label}, nil
}
