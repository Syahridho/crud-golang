package main

import (	
	"github.com/gin-gonic/gin"
  "crud-gin-gorm/initializers"
  "crud-gin-gorm/controllers"
)

func init() {
	initializers.LoadEnvVariables()
  initializers.ConnectToDB()
}


func main() {
  router := gin.Default()

  router.POST("/posts", controllers.PostsCreate)

  router.GET("/posts", controllers.PostsIndex) 
  router.GET("/posts/:id", controllers.PostsShow)

  router.PUT("/posts/:id", controllers.PostsUpdate)

  router.DELETE("/posts/:id", controllers.PostsDelete)

  router.Run()
}