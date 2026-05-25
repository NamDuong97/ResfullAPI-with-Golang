package main

import (
	"net/http"

	v1handler "doannam.com/start/internal/api/v1"
	v2handler "doannam.com/start/internal/api/v2"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	userHandlerV1 := v1handler.NewUserHandlerV1()
	productHandlerV1 := v1handler.NewProductHandlerV1()
	v1 := r.Group("/api/v1")
	{
		v1.GET("/users", userHandlerV1.GetUserV1)
		v1.GET("/users/:id", userHandlerV1.GetUserByIDV1)
		v1.POST("/users", userHandlerV1.PostUserV1)
		v1.PUT("/users/:id", userHandlerV1.PutUserByIDV1)
		v1.DELETE("/users/:id", userHandlerV1.DeleteUserByIDV1)

		v1.GET("/products", productHandlerV1.GetProductV1)
		v1.GET("/products/:id", productHandlerV1.GetProductByIDV1)
		v1.POST("/products", productHandlerV1.PostProductV1)
		v1.PUT("/products/:id", productHandlerV1.PutProductByIDV1)
		v1.DELETE("/products/:id", productHandlerV1.DeleteProductByIDV1)
	}

	userHandlerV2 := v2handler.NewUserHandlerV2()
	productHandlerV2 := v2handler.NewProductHandlerV2()
	v2 := r.Group("/api/v2")
	{
		v2.GET("/users", userHandlerV2.GetUserV2)
		v2.GET("/users/:id", userHandlerV2.GetUserByIDV2)
		v2.POST("/users", userHandlerV2.PostUserV2)
		v2.PUT("/users/:id", userHandlerV2.PutUserByIDV2)
		v2.DELETE("/users/:id", userHandlerV2.DeleteUserByIDV2)

		v2.GET("/products", productHandlerV2.GetProductV2)
		v2.GET("/products/:id", productHandlerV2.GetProductByIDV2)
		v2.POST("/products", productHandlerV2.PostProductV2)
		v2.PUT("/products/:id", productHandlerV2.PutProductByIDV2)
		v2.DELETE("/products/:id", productHandlerV2.DeleteProductByIDV2)
	}

	r.Run(":8080")
}
