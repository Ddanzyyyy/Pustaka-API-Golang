package main

import (

	"github.com/gin-gonic/gin"
	"pustaka_api/handler"
)

func main() {
	//API dengan framework Gin
	router := gin.Default()

	v1 := router.Group("/v1")

	v1.GET("/", handler.RootHandler)
	v1.GET("/hello", handler.HelloHandler)
	v1.GET("/books/:id/:title", handler.BooksHandler)
	v1.GET("/query", handler.QueryHandler)
	v1.POST("/books", handler.PostBooksHandler)
	// v1.POST("/title", posttitleHandler)
	// v1.PUT("/title", puttitleHandler)
	router.Run(":8080")
}






