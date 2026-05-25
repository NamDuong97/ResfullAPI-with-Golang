package v2handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandlerV2 struct{}

func NewProductHandlerV2() *ProductHandlerV2 {
	return &ProductHandlerV2{}
}

func (h *ProductHandlerV2) GetProductByIDV2(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Thong tin product voi ID: " + productID,
		"version": "v2",
	})
}

func (h *ProductHandlerV2) PostProductV2(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"data":    "Product created successfully",
		"version": "v2",
	})
}

func (h *ProductHandlerV2) GetProductV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data":    "Danh sach products",
		"version": "v2",
	})
}

func (h *ProductHandlerV2) PutProductByIDV2(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Cap nhat thong tin product voi ID: " + productID,
		"version": "v2",
	})
}

func (h *ProductHandlerV2) DeleteProductByIDV2(c *gin.Context) {
	productID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"data":    "Xoa product voi ID: " + productID,
		"version": "v2",
	})
}
