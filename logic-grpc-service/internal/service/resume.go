package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"time"

	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/eino"
	minioClient "logic-grpc-service/internal/minio"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/parser"
	"logic-grpc-service/internal/qdrant"
	pb "logic-grpc-service/resume"

	"github.com/minio/minio-go/v7"
)

type ResumeServer struct {
	pb.UnimplementedResumeServiceServer
}

// 校验文件格式：仅允许 PDF、DOC、DOCX
var allowedExt = map[string]bool{".pdf": true, ".doc": true, ".docx": true}

func (s *ResumeServer) UploadResume(ctx context.Context, req *pb.UploadResumeReq) (*pb.UploadResumeResp, error) {
	ext := strings.ToLower(filepath.Ext(req.FileName))
	if !allowedExt[ext] {
		return nil, errors.New("仅支持 PDF、DOC、DOCX 格式")
	}

	// 上传到 Minio
	objectName := fmt.Sprintf("%d/%d_%s", req.UserId, time.Now().UnixMilli(), req.FileName)
	_, err := minioClient.Client.PutObject(ctx, minioClient.ResumeBucket, objectName,
		bytes.NewReader(req.FileData), int64(len(req.FileData)), minio.PutObjectOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("上传文件失败: %v", err)
	}

	// 入库
	fileType := ext[1:] // 去掉前面的点
	resume := model.Resume{
		UserID:   req.UserId,
		FileName: req.FileName,
		FileURL:  objectName,
		FileSize: int64(len(req.FileData)),
		FileType: fileType,
	}
	if err := dao.DB.Create(&resume).Error; err != nil {
		return nil, err
	}

	// RAG：从文件中提取文本 → 向量化 → 存入 Qdrant
	qdrant.EnsureCollection(ctx)
	resumeText := parser.ExtractText(req.FileData, req.FileName)
	if resumeText == "" {
		resumeText = req.FileName // 降级：文件名
	}
	log.Printf("提取文本长度: %d", len(resumeText))
	vecs, embErr := eino.EmbedderClient.EmbedStrings(ctx, []string{resumeText})
	if embErr != nil {
		log.Printf("Embedding 失败: %v", embErr)
	} else if len(vecs) == 0 {
		log.Println("Embedding 返回空向量")
	} else {
		log.Printf("向量维度: %d, 正在存入 Qdrant...", len(vecs[0]))
		if err := qdrant.UpsertVector(ctx, resume.ID, vecs[0], map[string]string{
			"resume_id": fmt.Sprintf("%d", resume.ID),
			"user_id":   fmt.Sprintf("%d", req.UserId),
			"file_name": req.FileName,
			"raw_text":  resumeText,
		}); err != nil {
			log.Printf("Qdrant 存入失败: %v", err)
		} else {
			log.Println("Qdrant 向量存入成功")
		}
	}

	return &pb.UploadResumeResp{ResumeId: resume.ID, FileUrl: objectName}, nil
}

func (s *ResumeServer) DownloadResume(ctx context.Context, req *pb.DownloadResumeReq) (*pb.DownloadResumeResp, error) {
	var resume model.Resume
	if err := dao.DB.First(&resume, req.ResumeId).Error; err != nil {
		return nil, errors.New("简历不存在")
	}

	obj, err := minioClient.Client.GetObject(ctx, minioClient.ResumeBucket, resume.FileURL, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("下载文件失败: %v", err)
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, err
	}
	return &pb.DownloadResumeResp{FileName: resume.FileName, FileData: data}, nil
}

func (s *ResumeServer) GetResumeText(ctx context.Context, req *pb.GetResumeTextReq) (*pb.GetResumeTextResp, error) {
	var resume model.Resume
	if err := dao.DB.First(&resume, req.ResumeId).Error; err != nil {
		return nil, errors.New("简历不存在")
	}
	// 从 MinIO 下载文件
	obj, err := minioClient.Client.GetObject(ctx, minioClient.ResumeBucket, resume.FileURL, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}
	defer obj.Close()
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, err
	}
	// 提取文本
	text := parser.ExtractText(data, resume.FileName)
	return &pb.GetResumeTextResp{
		FileName: resume.FileName,
		FileType: resume.FileType,
		Text:     text,
	}, nil
}

func (s *ResumeServer) DeleteResume(ctx context.Context, req *pb.DeleteResumeReq) (*pb.CommonReply, error) {
	var resume model.Resume
	if err := dao.DB.Where("id = ? AND user_id = ?", req.ResumeId, req.UserId).First(&resume).Error; err != nil {
		return nil, errors.New("简历不存在或无权操作")
	}
	// 删 MinIO 文件
	minioClient.Client.RemoveObject(ctx, minioClient.ResumeBucket, resume.FileURL, minio.RemoveObjectOptions{})
	// 删 MySQL 记录
	dao.DB.Delete(&resume)
	// 删 Qdrant 向量
	qdrant.DeletePoint(ctx, resume.ID)

	return &pb.CommonReply{Code: 0, Msg: "已删除"}, nil
}

func (s *ResumeServer) GetMyResumes(ctx context.Context, req *pb.GetMyResumesReq) (*pb.GetMyResumesResp, error) {
	var list []model.Resume
	dao.DB.Where("user_id = ?", req.UserId).Order("created_at DESC").Find(&list)

	var pbList []*pb.Resume
	for _, r := range list {
		pbList = append(pbList, &pb.Resume{
			Id:        r.ID,
			UserId:    r.UserID,
			FileName:  r.FileName,
			FileUrl:   r.FileURL,
			FileSize:  r.FileSize,
			FileType:  r.FileType,
			CreatedAt: r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return &pb.GetMyResumesResp{List: pbList}, nil
}
