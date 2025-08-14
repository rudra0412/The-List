package main

import (
	"TheList/controllers"
	_ "TheList/docs"
	firebaseapp "TheList/firebase"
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
	_ = firebaseapp.Init()
	defer firebaseapp.Close()

	r := gin.Default()

	// Users
	r.POST("/users/register", controllers.RegisterUser)
	r.POST("/users/login", controllers.LoginUser)
	r.GET("/users/id/:id", controllers.GetUserById)
	r.GET("/users/by-email", controllers.GetUserByEmailQuery) // ?email=...

	// Groups & membership (subcollection)
	r.POST("/groups", controllers.CreateGroup)
	r.POST("/groups/:group_id/members", controllers.AddMember)
	r.DELETE("/groups/:group_id/members/:user_id", controllers.RemoveMember)
	r.GET("/users/:user_id/groups", controllers.GetUserGroups)

	// Items (subcollection under groups)
	r.POST("/groups/:group_id/items", controllers.CreateItem)
	r.GET("/groups/:group_id/items", controllers.ListGroupItems)
	r.PUT("/groups/:group_id/items/:item_id", controllers.UpdateItem)
	r.DELETE("/groups/:group_id/items/:item_id", controllers.DeleteItem)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	err := r.Run()
	if err != nil {
		return
	}
}
