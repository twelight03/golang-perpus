package controllers

import (
	"net/http"
	"strconv"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func Rak(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	// Pagination Setup
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || (limit != 5 && limit != 10 && limit != 15) {
		limit = 5
	}

	offset := (page - 1) * limit

	var total int64
	config.DB.Model(&models.Rak{}).Count(&total)

	var rak []models.Rak
	config.DB.Limit(limit).Offset(offset).Find(&rak)

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	hasPrev := page > 1
	hasNext := page < totalPages
	prevPage := page - 1
	nextPage := page + 1

	var pages []int
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	c.HTML(http.StatusOK, "rak", gin.H{
		"title":      "Data Rak",
		"user":       user,
		"content":    "rak",
		"rak":        rak,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
		"offset":     offset,
		"limit":      limit,
		"hasPrev":    hasPrev,
		"hasNext":    hasNext,
		"prevPage":   prevPage,
		"nextPage":   nextPage,
		"pages":      pages,
	})
}

func StoreRak(c *gin.Context) {
	namaRak := c.PostForm("nama_rak")
	lokasi := c.PostForm("lokasi")

	rak := models.Rak{
		NamaRak: namaRak,
		Lokasi:  lokasi,
	}

	config.DB.Create(&rak)
	c.Redirect(http.StatusSeeOther, "/rak")
}

func DeleteRak(c *gin.Context) {
	id := c.Param("id")
	var rak models.Rak
	config.DB.First(&rak, id)
	config.DB.Delete(&rak)
	c.Redirect(http.StatusSeeOther, "/rak")
}

func EditRak(c *gin.Context) {
	id := c.Param("id")
	var rak models.Rak
	config.DB.First(&rak, id)
	c.JSON(http.StatusOK, rak)
}

func UpdateRak(c *gin.Context) {
	id := c.PostForm("id_rak")
	var rak models.Rak
	config.DB.First(&rak, id)

	rak.NamaRak = c.PostForm("nama_rak")
	rak.Lokasi = c.PostForm("lokasi")

	config.DB.Save(&rak)
	c.Redirect(http.StatusSeeOther, "/rak")
}
