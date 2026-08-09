package handler

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	pb "logic-grpc-service/resume"
	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/middleware"
)

func UploadResume(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "请选择文件"})
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "读取文件失败"})
		return
	}

	resp, err := grpcclient.ResumeClient.UploadResume(c.Request.Context(), &pb.UploadResumeReq{
		UserId:   middleware.GetUserID(c),
		FileName: header.Filename,
		FileData: fileData,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "上传成功", "data": resp})
}

func DownloadResume(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	resp, err := grpcclient.ResumeClient.DownloadResume(c.Request.Context(), &pb.DownloadResumeReq{ResumeId: id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	contentType := "application/octet-stream"
	switch filepath.Ext(resp.FileName) {
	case ".pdf":
		contentType = "application/pdf"
	case ".docx":
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".doc":
		contentType = "application/msword"
	}
	c.Header("Content-Disposition", "inline; filename=\""+resp.FileName+"\"")
	c.Data(http.StatusOK, contentType, resp.FileData)
}

func GetMyResumes(c *gin.Context) {
	resp, err := grpcclient.ResumeClient.GetMyResumes(c.Request.Context(), &pb.GetMyResumesReq{
		UserId: middleware.GetUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func GetResumeText(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	resp, err := grpcclient.ResumeClient.GetResumeText(c.Request.Context(), &pb.GetResumeTextReq{ResumeId: id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func DeleteResume(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	resp, err := grpcclient.ResumeClient.DeleteResume(c.Request.Context(), &pb.DeleteResumeReq{
		UserId:   middleware.GetUserID(c),
		ResumeId: id,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}
