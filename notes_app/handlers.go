package main

import (
	"github.com/gin-gonic/gin"
)

// CREATE
func CreateNote(c *gin.Context) {
	var note Note
	c.BindJSON(&note)
	DB.Create(&note)
	c.JSON(200, note)
}

// GET ALL
func GetNotes(c *gin.Context) {
	var notes []Note
	DB.Find(&notes)
	c.JSON(200, notes)
}

// GET ONE
func GetNote(c *gin.Context) {
	var note Note
	DB.First(&note, c.Param("id"))
	c.JSON(200, note)
}

// UPDATE
func UpdateNote(c *gin.Context) {
	var note Note
	DB.First(&note, c.Param("id"))
	c.BindJSON(&note)
	DB.Save(&note)
	c.JSON(200, note)
}

// DELETE
func DeleteNote(c *gin.Context) {
	DB.Delete(&Note{}, c.Param("id"))
	c.JSON(200, gin.H{"msg": "deleted"})
}

// SEARCH
func SearchNotes(c *gin.Context) {
	var notes []Note
	title := c.Param("title")
	DB.Where("title ILIKE ?", "%"+title+"%").Find(&notes)
	c.JSON(200, notes)
}

// COUNT
func CountNotes(c *gin.Context) {
	var count int64
	DB.Model(&Note{}).Count(&count)
	c.JSON(200, gin.H{"count": count})
}

// DELETE ALL
func DeleteAllNotes(c *gin.Context) {
	DB.Where("1=1").Delete(&Note{})
	c.JSON(200, gin.H{"msg": "all deleted"})
}

// PATCH TITLE
func UpdateTitleOnly(c *gin.Context) {
	var note Note
	DB.First(&note, c.Param("id"))

	var input struct {
		Title string
	}

	c.BindJSON(&input)
	note.Title = input.Title
	DB.Save(&note)

	c.JSON(200, note)
}

// HEALTH
func HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok"})
}
