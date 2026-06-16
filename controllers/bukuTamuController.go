package controllers

import (
	"net/http"
	"strconv"
	"time"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func BukuTamuPublic(c *gin.Context) {
	// Fetch today's visitors (from 00:00:00 till now)
	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var todayGuests []models.BukuTamu
	config.DB.Where("tanggal >= ?", startOfToday).Order("tanggal desc").Find(&todayGuests)

	// Session check to show Admin Panel link in public view if they are already logged in
	session := sessions.Default(c)
	user := session.Get("user")
	isLoggedIn := user != nil

	c.HTML(http.StatusOK, "buku_tamu_public.html", gin.H{
		"title":      "Buku Tamu Perpustakaan",
		"guests":     todayGuests,
		"isLoggedIn": isLoggedIn,
		"now":        now,
	})
}

// StoreBukuTamuPublic saves a public visitor entry
func StoreBukuTamuPublic(c *gin.Context) {
	nama := c.PostForm("nama")
	instansi := c.PostForm("instansi")
	keperluan := c.PostForm("keperluan")

	if nama == "" || instansi == "" || keperluan == "" {
		c.Redirect(http.StatusSeeOther, "/buku-tamu?error=Semua kolom wajib diisi!")
		return
	}

	tamu := models.BukuTamu{
		Tanggal:   time.Now(),
		Nama:      nama,
		Instansi:  instansi,
		Keperluan: keperluan,
	}

	if err := config.DB.Create(&tamu).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/buku-tamu?error=Gagal mencatat kunjungan.")
		return
	}

	c.Redirect(http.StatusSeeOther, "/buku-tamu?success=Selamat datang! Kunjungan Anda berhasil dicatat.")
}

// BukuTamuAdmin renders the administrator guestbook management dashboard
func BukuTamuAdmin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	// Search & filters
	searchVal := c.Query("search")
	
	// Pagination Setup
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	query := config.DB.Model(&models.BukuTamu{})

	if searchVal != "" {
		query = query.Where("nama LIKE ? OR instansi LIKE ? OR keperluan LIKE ?", "%"+searchVal+"%", "%"+searchVal+"%", "%"+searchVal+"%")
	}

	var total int64
	query.Count(&total)

	var guests []models.BukuTamu
	query.Order("tanggal desc").Limit(limit).Offset(offset).Find(&guests)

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

	c.HTML(http.StatusOK, "buku_tamu_admin", gin.H{
		"title":      "Manajemen Buku Tamu",
		"user":       user,
		"content":    "buku_tamu_admin",
		"guests":     guests,
		"search":     searchVal,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
		"hasPrev":    hasPrev,
		"hasNext":    hasNext,
		"prevPage":   prevPage,
		"nextPage":   nextPage,
		"pages":      pages,
		"offset":     offset,
	})
}

// StoreBukuTamuAdmin saves a guest record manually from the admin panel
func StoreBukuTamuAdmin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	nama := c.PostForm("nama")
	instansi := c.PostForm("instansi")
	keperluan := c.PostForm("keperluan")
	tanggalStr := c.PostForm("tanggal")

	if nama == "" || instansi == "" || keperluan == "" {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Semua kolom wajib diisi!")
		return
	}

	tanggal := time.Now()
	if tanggalStr != "" {
		parsedDate, err := time.Parse("2006-01-02T15:04", tanggalStr)
		if err == nil {
			tanggal = parsedDate
		}
	}

	tamu := models.BukuTamu{
		Tanggal:   tanggal,
		Nama:      nama,
		Instansi:  instansi,
		Keperluan: keperluan,
	}

	if err := config.DB.Create(&tamu).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Gagal mencatat kunjungan.")
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?success=Data kunjungan berhasil ditambahkan.")
}

// EditBukuTamuAdmin displays edit visitor page for admin
func EditBukuTamuAdmin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var tamu models.BukuTamu
	if err := config.DB.First(&tamu, id).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Data tidak ditemukan.")
		return
	}

	c.HTML(http.StatusOK, "buku_tamu_edit", gin.H{
		"title":   "Edit Kunjungan Tamu",
		"user":    user,
		"content": "buku_tamu_edit",
		"tamu":    tamu,
	})
}

// UpdateBukuTamuAdmin updates guest details
func UpdateBukuTamuAdmin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	idStr := c.PostForm("id_tamu")
	id, _ := strconv.Atoi(idStr)

	var tamu models.BukuTamu
	if err := config.DB.First(&tamu, id).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Data tidak ditemukan.")
		return
	}

	nama := c.PostForm("nama")
	instansi := c.PostForm("instansi")
	keperluan := c.PostForm("keperluan")
	tanggalStr := c.PostForm("tanggal")

	if nama == "" || instansi == "" || keperluan == "" {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Semua kolom wajib diisi!")
		return
	}

	// Parse date if changed
	if tanggalStr != "" {
		parsedDate, err := time.Parse("2006-01-02T15:04", tanggalStr)
		if err == nil {
			tamu.Tanggal = parsedDate
		}
	}

	tamu.Nama = nama
	tamu.Instansi = instansi
	tamu.Keperluan = keperluan

	if err := config.DB.Save(&tamu).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Gagal memperbarui data tamu.")
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?success=Data tamu berhasil diperbarui.")
}

// DeleteBukuTamuAdmin deletes a visitor record
func DeleteBukuTamuAdmin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var tamu models.BukuTamu
	if err := config.DB.First(&tamu, id).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Data tidak ditemukan.")
		return
	}

	if err := config.DB.Delete(&tamu).Error; err != nil {
		c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?error=Gagal menghapus data tamu.")
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/buku-tamu?success=Data tamu berhasil dihapus.")
}
