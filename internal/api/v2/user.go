package v2handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandlerV2 struct{}

func NewUserHandlerV2() *UserHandlerV2 {
	return &UserHandlerV2{}
}

func (h *UserHandlerV2) GetUserByIDV2(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Thong tin user voi ID: " + userID,
		"version": "v2",
	})
}

func (h *UserHandlerV2) PostUserV2(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"data":    "User created successfully",
		"version": "v2",
	})
}

func (h *UserHandlerV2) GetUserV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data":    "Danh sach users",
		"version": "v2",
	})
}

func (h *UserHandlerV2) PutUserByIDV2(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Cap nhat thong tin user voi ID: " + userID,
		"version": "v2",
	})
}

func (h *UserHandlerV2) DeleteUserByIDV2(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Xoa user voi ID: " + userID,
		"version": "v2",
	})
}
