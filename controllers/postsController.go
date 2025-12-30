package controllers

import (
	"github.com/gin-gonic/gin"	
	"crud-gin-gorm/models"
	"crud-gin-gorm/initializers"
)

func PostsCreate(c *gin.Context) {
    // Get data off req body
    var body struct {
        Body  string `json:"body"`  
        Title string `json:"title"` 
    }

    // Gunakan BindJSON agar lebih spesifik
    if err := c.BindJSON(&body); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request body"})
        return
    }

    // Create a post
    post := models.Post{Title: body.Title, Body: body.Body}

    result := initializers.DB.Create(&post) 

    if result.Error != nil {
        c.JSON(400, gin.H{
            "error": result.Error.Error(),
        })
        return
    }

    // Return it
    c.JSON(200, gin.H{
        "post": post,
    })  
}

func PostsIndex(c *gin.Context) {
	// Get the posts
	var posts []models.Post
	initializers.DB.Find(&posts)

	// Respond with them
	c.JSON(200, gin.H{
		"posts": posts,
	})
}

func PostsShow(c *gin.Context) {
	// get id off url
	id := c.Param("id")

	// Get the posts
	var post models.Post
	initializers.DB.First(&post, id)

	// Respond with them
	c.JSON(200, gin.H{
		"posts": post,
	})
}

func PostsUpdate(c *gin.Context) {
	// get id off the url
	id := c.Param("id")

	// get the data off req body
	var body struct {
		Body string `json:"body"`
		Title string `json:"title"`
	}

	c.Bind(&body)

	// find the post were
	var post models.Post
	initializers.DB.First(&post, id)

	// update the post
	initializers.DB.Model(&post).Updates(models.Post{
		Title: body.Title,
		Body: body.Body,
	})

	// return the updated post
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostsDelete(c *gin.Context) {
	// get the id off the url 
	id := c.Param("id")

	// delete the post 
	initializers.DB.Delete(&models.Post{}, id)

	// respond
	c.JSON(200, gin.H{
		"message": "Post Delete",
	})
}