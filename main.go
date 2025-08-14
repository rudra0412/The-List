package main

import (
	"TheList/controllers"
	"TheList/database"
	_ "TheList/docs"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Grocery API
// @version 1.0
// @description API for managing users, groups, and grocery items
// @host localhost:8080
// @BasePath /
//
// @schemes http
func main() {
	database.Connect()
	router := gin.Default()

	router.POST("/users/register", controllers.RegisterUser)
	router.POST("/users/login", controllers.LoginUser)
	router.GET("/users/id/:id", controllers.GetUserById)
	router.GET("/users/email", controllers.GetUserByEmailQuery)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	err := router.Run()
	if err != nil {
		return
	}
}
