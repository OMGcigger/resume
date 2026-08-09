package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	pb "logic-grpc-service/resume"
	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/middleware"
)

func CreatePosition(c *gin.Context) {
	var req pb.CreatePositionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.HrId = middleware.GetUserID(c)
	resp, err := grpcclient.PositionClient.CreatePosition(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func UpdatePosition(c *gin.Context) {
	var req pb.UpdatePositionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.HrId = middleware.GetUserID(c)
	resp, err := grpcclient.PositionClient.UpdatePosition(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func DeletePosition(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	req := &pb.DeletePositionReq{
		PositionId: id,
		HrId:       middleware.GetUserID(c),
	}
	resp, err := grpcclient.PositionClient.DeletePosition(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func ListPositions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status := c.Query("status")

	resp, err := grpcclient.PositionClient.ListPositions(c.Request.Context(), &pb.ListPositionsReq{
		Page:     int32(page),
		PageSize: int32(pageSize),
		Status:   status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func GetPosition(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	resp, err := grpcclient.PositionClient.GetPosition(c.Request.Context(), &pb.GetPositionReq{PositionId: id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func ListMyPositions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	resp, err := grpcclient.PositionClient.ListMyPositions(c.Request.Context(), &pb.ListPositionsReq{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}
