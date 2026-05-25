package v1handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandlerV1 struct{}

func NewProductHandlerV1() *ProductHandlerV1 {
	return &ProductHandlerV1{}
}

func (h *ProductHandlerV1) GetProductByIDV1(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Thong tin product voi ID: " + productID,
	})
}

func (h *ProductHandlerV1) PostProductV1(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"data": "Product created successfully",
	})
}

func (h *ProductHandlerV1) GetProductV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": "Danh sach products",
	})
}

func (h *ProductHandlerV1) PutProductByIDV1(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Cap nhat thong tin product voi ID: " + productID,
	})
}

func (h *ProductHandlerV1) DeleteProductByIDV1(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data": "Xoa product voi ID: " + productID,
	})
}
