package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	pb "logic-grpc-service/resume"
	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/middleware"
)

func SaveProfile(c *gin.Context) {
	var req pb.SaveProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.UserId = middleware.GetUserID(c)
	resp, err := grpcclient.ProfileClient.SaveProfile(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": resp.Code, "msg": resp.Msg})
}

func GetProfile(c *gin.Context) {
	resp, err := grpcclient.ProfileClient.GetProfile(c.Request.Context(), &pb.GetProfileReq{
		UserId: middleware.GetUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}
