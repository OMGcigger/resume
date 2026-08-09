package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	pb "logic-grpc-service/resume"
	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/middleware"
)

func Apply(c *gin.Context) {
	var req pb.ApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.UserId = middleware.GetUserID(c)
	resp, err := grpcclient.ApplicationClient.Apply(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func ListAppByPosition(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	resp, err := grpcclient.ApplicationClient.ListAppByPosition(c.Request.Context(), &pb.ListAppByPositionReq{
		PositionId: id,
		Page:       int32(page),
		PageSize:   int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func ListMyApplications(c *gin.Context) {
	resp, err := grpcclient.ApplicationClient.ListMyApplications(c.Request.Context(), &pb.ListMyAppReq{
		UserId: middleware.GetUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func UpdateAppStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	resp, err := grpcclient.ApplicationClient.UpdateStatus(c.Request.Context(), &pb.UpdateAppStatusReq{
		ApplicationId: id,
		Status:        body.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func WithdrawApplication(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	resp, err := grpcclient.ApplicationClient.Withdraw(c.Request.Context(), &pb.WithdrawReq{
		UserId:        middleware.GetUserID(c),
		ApplicationId: id,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}
