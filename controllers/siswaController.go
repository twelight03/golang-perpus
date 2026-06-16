package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func Siswa(c *gin.Context) {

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
	config.DB.Model(&models.Siswa{}).Count(&total)

	var siswa []models.Siswa
	config.DB.Limit(limit).Offset(offset).Find(&siswa)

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

	fmt.Printf("[DEBUG] Siswa Pagination - page: %d, limit: %d, total: %d, totalPages: %d, offset: %d, hasPrev: %t, hasNext: %t, prevPage: %d, nextPage: %d, pages: %v\n",
		page, limit, total, totalPages, offset, hasPrev, hasNext, prevPage, nextPage, pages)

	c.HTML(http.StatusOK, "siswa", gin.H{
		"title":      "Data Siswa",
		"user":       user,
		"content":    "siswa",
		"siswa":      siswa,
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

func StoreSiswa(c *gin.Context) {

	nis := c.PostForm("nis")
	nama := c.PostForm("nama_siswa")
	jk := c.PostForm("jenis_kelamin")
	kelas := c.PostForm("kelas")
	alamat := c.PostForm("alamat")

	file, err := c.FormFile("foto")

	filename := ""

	if err == nil {

		filename = filepath.Base(file.Filename)

		os.MkdirAll("./static/uploads/siswa", 0755)
		c.SaveUploadedFile(
			file,
			"./static/uploads/siswa/"+filename,
		)
	}

	siswa := models.Siswa{
		NIS:          nis,
		NamaSiswa:    nama,
		JenisKelamin: jk,
		Kelas:        kelas,
		Alamat:       alamat,
		Foto:         filename,
	}

	config.DB.Create(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func DeleteSiswa(c *gin.Context) {

	id := c.Param("id")

	var siswa models.Siswa

	config.DB.First(&siswa, id)

	// hapus foto
	if siswa.Foto != "" {

		os.Remove("./static/uploads/siswa/" + siswa.Foto)
	}

	config.DB.Delete(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func EditSiswa(c *gin.Context) {

	id := c.Param("id")

	var siswa models.Siswa

	config.DB.First(&siswa, id)

	c.JSON(http.StatusOK, siswa)
}

func UpdateSiswa(c *gin.Context) {

	id := c.PostForm("id_siswa")

	var siswa models.Siswa

	config.DB.First(&siswa, id)

	siswa.NIS = c.PostForm("nis")
	siswa.NamaSiswa = c.PostForm("nama_siswa")
	siswa.JenisKelamin = c.PostForm("jenis_kelamin")
	siswa.Kelas = c.PostForm("kelas")
	siswa.Alamat = c.PostForm("alamat")

	file, err := c.FormFile("foto")

	if err == nil {

		// hapus foto lama
		if siswa.Foto != "" {
			os.Remove("./static/uploads/siswa/" + siswa.Foto)
		}

		filename := filepath.Base(file.Filename)

		os.MkdirAll("./static/uploads/siswa", 0755)
		c.SaveUploadedFile(
			file,
			"./static/uploads/siswa/"+filename,
		)

		siswa.Foto = filename
	}

	config.DB.Save(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func GetSiswa(c *gin.Context) {

	id := c.Param("id")

	intID, _ := strconv.Atoi(id)

	var siswa models.Siswa

	config.DB.First(&siswa, intID)

	c.JSON(http.StatusOK, siswa)
}