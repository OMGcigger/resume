package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	pb "logic-grpc-service/resume"
	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/middleware"
)

func Chat(c *gin.Context) {
	var body struct {
		Question string `json:"question"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	userID := middleware.GetUserID(c)
	role := middleware.GetRole(c)

	resp, err := grpcclient.AIClient.Chat(c.Request.Context(), &pb.ChatReq{
		UserId:   userID,
		Question: body.Question,
		Role:     role,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func ChatStream(c *gin.Context) {
	var body struct {
		Question string `json:"question"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	userID := middleware.GetUserID(c)
	role := middleware.GetRole(c)

	stream, err := grpcclient.AIClient.ChatStream(c.Request.Context(), &pb.ChatReq{
		UserId:   userID,
		Question: body.Question,
		Role:     role,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Flush()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
			c.Writer.Flush()
			return
		}
		if err != nil {
			return
		}
		data, _ := json.Marshal(map[string]string{"content": chunk.Content})
		fmt.Fprintf(c.Writer, "data: %s\n\n", data)
		c.Writer.Flush()
	}
}

func LoadHistory(c *gin.Context) {
	resp, err := grpcclient.AIClient.LoadHistory(c.Request.Context(), &pb.LoadHistoryReq{
		UserId: middleware.GetUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}
