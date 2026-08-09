package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/resume"
)

type ProfileServer struct {
	pb.UnimplementedProfileServiceServer
}

func (s *ProfileServer) SaveProfile(ctx context.Context, req *pb.SaveProfileReq) (*pb.CommonReply, error) {
	if req.Name == "" || req.Phone == "" {
		return nil, errors.New("姓名和联系电话为必填项")
	}

	var profile model.CandidateProfile
	err := dao.DB.Where("user_id = ?", req.UserId).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 新建
		profile = model.CandidateProfile{
			UserID:     req.UserId,
			Name:       req.Name,
			Phone:      req.Phone,
			Education:  req.Education,
			School:     req.School,
			Experience: req.Experience,
			Skills:     req.Skills,
		}
		if err := dao.DB.Create(&profile).Error; err != nil {
			return nil, err
		}
		return &pb.CommonReply{Code: 0, Msg: "档案创建成功"}, nil
	}

	// 更新
	updates := map[string]interface{}{
		"name":       req.Name,
		"phone":      req.Phone,
		"education":  req.Education,
		"school":     req.School,
		"experience": req.Experience,
		"skills":     req.Skills,
	}
	dao.DB.Model(&profile).Updates(updates)
	return &pb.CommonReply{Code: 0, Msg: "档案更新成功"}, nil
}

func (s *ProfileServer) GetProfile(ctx context.Context, req *pb.GetProfileReq) (*pb.ProfileResp, error) {
	var profile model.CandidateProfile
	if err := dao.DB.Where("user_id = ?", req.UserId).First(&profile).Error; err != nil {
		return nil, errors.New("未找到个人档案")
	}
	return &pb.ProfileResp{
		UserId:     profile.UserID,
		Name:       profile.Name,
		Phone:      profile.Phone,
		Education:  profile.Education,
		School:     profile.School,
		Experience: profile.Experience,
		Skills:     profile.Skills,
	}, nil
}
