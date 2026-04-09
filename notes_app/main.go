package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	ConnectDB()
	DB.AutoMigrate(&Note{})

	// 10 endpoints
	r.POST("/notes", CreateNote)
	r.GET("/notes", GetNotes)
	r.GET("/notes/:id", GetNote)
	r.PUT("/notes/:id", UpdateNote)
	r.DELETE("/notes/:id", DeleteNote)

	r.GET("/notes/search/:title", SearchNotes)
	r.GET("/notes/count", CountNotes)
	r.DELETE("/notes", DeleteAllNotes)
	r.PATCH("/notes/:id/title", UpdateTitleOnly)
	r.GET("/health", HealthCheck)

	r.Run()
}
