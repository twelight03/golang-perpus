package controllers

import (
	"net/http"
	"strconv"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func Kategori(c *gin.Context) {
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
	config.DB.Model(&models.Kategori{}).Count(&total)

	var kategori []models.Kategori
	config.DB.Limit(limit).Offset(offset).Find(&kategori)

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

	c.HTML(http.StatusOK, "kategori", gin.H{
		"title":      "Data Kategori",
		"user":       user,
		"content":    "kategori",
		"kategori":   kategori,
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

func StoreKategori(c *gin.Context) {
	namaKategori := c.PostForm("nama_kategori")

	kategori := models.Kategori{
		NamaKategori: namaKategori,
	}

	config.DB.Create(&kategori)
	c.Redirect(http.StatusSeeOther, "/kategori")
}

func DeleteKategori(c *gin.Context) {
	id := c.Param("id")
	var kategori models.Kategori
	config.DB.First(&kategori, id)
	config.DB.Delete(&kategori)
	c.Redirect(http.StatusSeeOther, "/kategori")
}

func EditKategori(c *gin.Context) {
	id := c.Param("id")
	var kategori models.Kategori
	config.DB.First(&kategori, id)
	c.JSON(http.StatusOK, kategori)
}

func UpdateKategori(c *gin.Context) {
	id := c.PostForm("id_kategori")
	var kategori models.Kategori
	config.DB.First(&kategori, id)

	kategori.NamaKategori = c.PostForm("nama_kategori")

	config.DB.Save(&kategori)
	c.Redirect(http.StatusSeeOther, "/kategori")
}
