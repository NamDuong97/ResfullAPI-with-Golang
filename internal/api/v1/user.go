package v1handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandlerV1 struct{}

func NewUserHandlerV1() *UserHandlerV1 {
	return &UserHandlerV1{}
}

func (h *UserHandlerV1) GetUserByIDV1(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Thong tin user voi ID: " + userID,
	})
}

func (h *UserHandlerV1) PostUserV1(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"data": "User created successfully",
	})
}

func (h *UserHandlerV1) GetUserV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": "Danh sach users",
	})
}

func (h *UserHandlerV1) PutUserByIDV1(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Cap nhat thong tin user voi ID: " + userID,
	})
}

func (h *UserHandlerV1) DeleteUserByIDV1(c *gin.Context) {
	userID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Xoa user voi ID: " + userID,
	})
}
