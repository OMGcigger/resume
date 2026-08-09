package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/model"
	pb "logic-grpc-service/resume"
)

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
}

func (s *AuthServer) Register(ctx context.Context, req *pb.RegisterReq) (*pb.RegisterResp, error) {
	if req.Role != "hr" && req.Role != "candidate" {
		return nil, errors.New("角色只能是 hr 或 candidate")
	}

	var exist model.User
	if err := dao.DB.Where("username = ?", req.Username).First(&exist).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := model.User{
		Username: req.Username,
		Password: string(hash),
		Role:     req.Role,
	}
	if err := dao.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &pb.RegisterResp{UserId: user.ID, Token: token}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginResp, error) {
	var user model.User
	if err := dao.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 角色校验：防止 HR 登候选人端，或候选人登 HR 端
	if req.Role != "" && user.Role != req.Role {
		if user.Role == "hr" {
			return nil, errors.New("该账号为HR账号，请前往HR端登录")
		}
		return nil, errors.New("该账号为候选人账号，请前往候选人端登录")
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &pb.LoginResp{UserId: user.ID, Token: token, Role: user.Role}, nil
}

func generateToken(userID int64, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(30 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Cfg.JWT.Secret))
}
