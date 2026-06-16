package controllers

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func downloadQR(data string, destPath string) error {
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	qrUrl := "https://api.qrserver.com/v1/create-qr-code/?size=150x150&data=" + url.QueryEscape(data)
	
	resp, err := http.Get(qrUrl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()
	
	_, err = io.Copy(out, resp.Body)
	return err
}

func Buku(c *gin.Context) {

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
	config.DB.Model(&models.Buku{}).Count(&total)

	var buku []models.Buku
	// Preload Kategori and Rak relations
	config.DB.Preload("Kategori").Preload("Rak").Limit(limit).Offset(offset).Find(&buku)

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

	// Load all Categories and Shelves for dropdowns
	var kategori []models.Kategori
	var rak []models.Rak
	config.DB.Find(&kategori)
	config.DB.Find(&rak)

	c.HTML(http.StatusOK, "buku", gin.H{
		"title":       "Data Buku",
		"user":        user,
		"content":     "buku",
		"buku":        buku,
		"kategori":    kategori,
		"rak":         rak,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"offset":      offset,
		"limit":       limit,
		"hasPrev":     hasPrev,
		"hasNext":     hasNext,
		"prevPage":    prevPage,
		"nextPage":    nextPage,
		"pages":       pages,
	})
}

func StoreBuku(c *gin.Context) {

	idBuku := c.PostForm("id_buku")
	isbn := c.PostForm("isbn")
	judul := c.PostForm("judul")
	pengarang := c.PostForm("pengarang")
	penerbit := c.PostForm("penerbit")
	tahunTerbit, _ := strconv.Atoi(c.PostForm("tahun_terbit"))
	stok, _ := strconv.Atoi(c.PostForm("stok"))
	idRak, _ := strconv.Atoi(c.PostForm("id_rak"))
	idKategori, _ := strconv.Atoi(c.PostForm("id_kategori"))
	qr := c.PostForm("qr")

	file, err := c.FormFile("cover")

	filename := ""

	if err == nil {

		filename = filepath.Base(file.Filename)

		os.MkdirAll("./static/uploads/cover", 0755)
		c.SaveUploadedFile(
			file,
			"./static/uploads/cover/"+filename,
		)
	}

	// Dynamic QR Code File Generation
	qrData := qr
	if qrData == "" {
		qrData = isbn
	}
	qrFilename := "qr_" + idBuku + ".png"
	downloadQR(qrData, "./static/uploads/qr/"+qrFilename)

	buku := models.Buku{
		IDBuku:             idBuku,
		ISBN:               isbn,
		Judul:              judul,
		Pengarang:          pengarang,
		Penerbit:           penerbit,
		TahunTerbit:        tahunTerbit,
		Stok:               stok,
		JumlahBukuTersedia: stok, 
		JumlahBukuDipinjam: 0,   
		IDRak:              idRak,
		IDKategori:         idKategori,
		QR:                 qrFilename,
		Cover:              filename,
	}

	config.DB.Create(&buku)

	c.Redirect(http.StatusSeeOther, "/buku")
}

func DeleteBuku(c *gin.Context) {

	id := c.Param("id")

	var buku models.Buku

	config.DB.First(&buku, "id_buku = ?", id)

	// delete cover
	if buku.Cover != "" {

		os.Remove("./static/uploads/cover/" + buku.Cover)
	}

	// delete qr
	if buku.QR != "" {

		os.Remove("./static/uploads/qr/" + buku.QR)
	}

	config.DB.Delete(&buku)

	c.Redirect(http.StatusSeeOther, "/buku")
}

func EditBuku(c *gin.Context) {

	id := c.Param("id")

	var buku models.Buku

	config.DB.Preload("Kategori").Preload("Rak").First(&buku, "id_buku = ?", id)

	c.JSON(http.StatusOK, buku)
}

func UpdateBuku(c *gin.Context) {

	id := c.PostForm("id_buku")

	var buku models.Buku

	config.DB.First(&buku, "id_buku = ?", id)

	buku.ISBN = c.PostForm("isbn")
	buku.Judul = c.PostForm("judul")
	buku.Pengarang = c.PostForm("pengarang")
	buku.Penerbit = c.PostForm("penerbit")
	buku.TahunTerbit, _ = strconv.Atoi(c.PostForm("tahun_terbit"))
	
	newStok, _ := strconv.Atoi(c.PostForm("stok"))
	buku.Stok = newStok
	
	// Recalculate available books based on new stock and current borrowed books
	buku.JumlahBukuTersedia = newStok - buku.JumlahBukuDipinjam
	if buku.JumlahBukuTersedia < 0 {
		buku.JumlahBukuTersedia = 0
	}
	
	buku.IDRak, _ = strconv.Atoi(c.PostForm("id_rak"))
	buku.IDKategori, _ = strconv.Atoi(c.PostForm("id_kategori"))
	
	qr := c.PostForm("qr")
	qrData := qr
	if qrData == "" {
		qrData = buku.ISBN
	}
	
	// Overwrite or create new QR image
	qrFilename := "qr_" + id + ".png"
	downloadQR(qrData, "./static/uploads/qr/"+qrFilename)
	buku.QR = qrFilename

	file, err := c.FormFile("cover")

	if err == nil {

		// delete old cover
		if buku.Cover != "" {
			os.Remove("./static/uploads/cover/" + buku.Cover)
		}

		filename := filepath.Base(file.Filename)

		os.MkdirAll("./static/uploads/cover", 0755)
		c.SaveUploadedFile(
			file,
			"./static/uploads/cover/"+filename,
		)

		buku.Cover = filename
	}

	config.DB.Save(&buku)

	c.Redirect(http.StatusSeeOther, "/buku")
}

// KatalogPublic renders the public book catalog for general users
func KatalogPublic(c *gin.Context) {
	// Search & category filters
	searchVal := c.Query("search")
	kategoriIdStr := c.Query("id_kategori")

	// Pagination Setup
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit := 8 // 8 books per page on public visual grid
	offset := (page - 1) * limit

	query := config.DB.Model(&models.Buku{}).Preload("Kategori").Preload("Rak")

	if searchVal != "" {
		query = query.Where("judul LIKE ? OR pengarang LIKE ? OR isbn LIKE ?", "%"+searchVal+"%", "%"+searchVal+"%", "%"+searchVal+"%")
	}

	if kategoriIdStr != "" {
		kategoriId, err := strconv.Atoi(kategoriIdStr)
		if err == nil {
			query = query.Where("id_kategori = ?", kategoriId)
		}
	}

	var total int64
	query.Count(&total)

	var paginatedBooks []models.Buku
	query.Limit(limit).Offset(offset).Find(&paginatedBooks)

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

	// Fetch all categories for filter dropdown
	var categories []models.Kategori
	config.DB.Find(&categories)

	// Session check to show dashboard button if they are admin
	session := sessions.Default(c)
	user := session.Get("user")
	isLoggedIn := user != nil

	c.HTML(http.StatusOK, "katalog_public.html", gin.H{
		"title":       "Katalog Buku Perpustakaan",
		"books":       paginatedBooks,
		"categories":  categories,
		"search":      searchVal,
		"selectedCat": kategoriIdStr,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"hasPrev":     hasPrev,
		"hasNext":     hasNext,
		"prevPage":    prevPage,
		"nextPage":    nextPage,
		"pages":       pages,
		"isLoggedIn":  isLoggedIn,
	})
}
