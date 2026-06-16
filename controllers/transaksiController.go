package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func Transaksi(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	username := session.Get("username")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	// Query Params for Filters
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	statusFilter := c.Query("status")
	searchSiswa := c.Query("search_siswa")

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

	query := config.DB.Model(&models.Transaksi{})

	if startDateStr != "" {
		t, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			query = query.Where("tb_transaksi.tanggal_pinjam >= ?", t)
		}
	}
	if endDateStr != "" {
		t, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			query = query.Where("tb_transaksi.tanggal_pinjam < ?", t.Add(24*time.Hour))
		}
	}
	if statusFilter != "" && statusFilter != "all" {
		query = query.Where("tb_transaksi.status = ?", statusFilter)
	}
	if searchSiswa != "" {
		query = query.Joins("join tb_siswa on tb_siswa.id_siswa = tb_transaksi.id_siswa").
			Where("tb_siswa.nama LIKE ?", "%"+searchSiswa+"%")
	}

	var total int64
	query.Count(&total)

	var transaksi []models.Transaksi
	// Preload all relations recursively and apply sorting/pagination
	query.Preload("Siswa").Preload("Admin").Preload("DetailTransaksi.Buku").
		Limit(limit).Offset(offset).Order("tb_transaksi.id_transaksi desc").
		Find(&transaksi)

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

	// Query lists for drop downs
	var siswaList []models.Siswa
	config.DB.Find(&siswaList)

	// Fetch current admin ID
	var admin models.Admin
	config.DB.Where("username = ?", username).First(&admin)

	c.HTML(http.StatusOK, "transaksi", gin.H{
		"title":        "Transaksi Perpustakaan",
		"user":         user,
		"adminID":      admin.IDAdmin,
		"content":      "transaksi",
		"transaksi":    transaksi,
		"siswaList":    siswaList,
		"page":         page,
		"totalPages":   totalPages,
		"total":        total,
		"offset":       offset,
		"limit":        limit,
		"hasPrev":      hasPrev,
		"hasNext":      hasNext,
		"prevPage":     prevPage,
		"nextPage":     nextPage,
		"pages":        pages,
		"startDate":    startDateStr,
		"endDate":      endDateStr,
		"statusFilter": statusFilter,
		"searchSiswa":  searchSiswa,
		"now":          time.Now(),
	})
}

// REST API endpoint to scan QR Code/ISBN of book
func ScanBukuQR(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kode QR atau ISBN kosong"})
		return
	}

	var buku models.Buku
	// Match by ISBN or QR
	err := config.DB.Preload("Kategori").Preload("Rak").Where("isbn = ? OR qr = ?", code, code).First(&buku).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, buku)
}

// REST API endpoint to check student quota dynamically
func CheckSiswaQuota(c *gin.Context) {
	idSiswaStr := c.Param("id_siswa")
	idSiswa, _ := strconv.Atoi(idSiswaStr)

	var activeBorrows int64
	// Count how many details are not returned ('P') for this student
	config.DB.Table("tb_detail_transaksi").
		Select("tb_detail_transaksi.id_detail").
		Joins("join tb_transaksi on tb_transaksi.id_transaksi = tb_detail_transaksi.id_transaksi").
		Where("tb_transaksi.id_siswa = ? AND tb_detail_transaksi.status_kembali = ?", idSiswa, "P").
		Count(&activeBorrows)

	remainingQuota := 3 - int(activeBorrows)
	if remainingQuota < 0 {
		remainingQuota = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"active_borrows":  activeBorrows,
		"remaining_quota": remainingQuota,
	})
}

// Store a new borrow transaction
func StoreTransaksi(c *gin.Context) {
	idSiswa, _ := strconv.Atoi(c.PostForm("id_siswa"))
	idAdmin, _ := strconv.Atoi(c.PostForm("id_admin"))
	
	// Support single or multiple books selection
	bookIDs := c.PostFormArray("id_buku[]")
	if len(bookIDs) == 0 {
		// Fallback to single ID
		singleID := c.PostForm("id_buku")
		if singleID != "" {
			bookIDs = append(bookIDs, singleID)
		}
	}

	if len(bookIDs) == 0 {
		c.HTML(http.StatusBadRequest, "transaksi", gin.H{"error": "Harap pilih minimal 1 buku!"})
		return
	}

	// 1. Quota Validation
	var activeBorrows int64
	config.DB.Table("tb_detail_transaksi").
		Select("tb_detail_transaksi.id_detail").
		Joins("join tb_transaksi on tb_transaksi.id_transaksi = tb_detail_transaksi.id_transaksi").
		Where("tb_transaksi.id_siswa = ? AND tb_detail_transaksi.status_kembali = ?", idSiswa, "P").
		Count(&activeBorrows)

	if int(activeBorrows)+len(bookIDs) > 3 {
		c.String(http.StatusBadRequest, fmt.Sprintf("Gagal! Siswa melebihi kuota maksimal peminjaman (Maksimal 3 buku, sedang meminjam %d, meminjam baru %d)", activeBorrows, len(bookIDs)))
		return
	}

	// 2. Begin GORM Transaction
	tx := config.DB.Begin()

	transaksi := models.Transaksi{
		IDSiswa:       idSiswa,
		IDAdmin:       idAdmin,
		TanggalPinjam: time.Now(),
		TglKembali:    time.Now().AddDate(0, 0, 14), // automatic tgl_kembali + 14 days
		Status:        "P",
	}

	if err := tx.Create(&transaksi).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusInternalServerError, "Gagal membuat transaksi")
		return
	}

	for _, bookID := range bookIDs {
		// Verify book stock and details
		var buku models.Buku
		if err := tx.First(&buku, "id_buku = ?", bookID).Error; err != nil {
			tx.Rollback()
			c.String(http.StatusBadRequest, "Buku tidak valid")
			return
		}

		if buku.JumlahBukuTersedia <= 0 {
			tx.Rollback()
			c.String(http.StatusBadRequest, fmt.Sprintf("Buku '%s' sedang habis/tidak tersedia!", buku.Judul))
			return
		}

		// Create transaction details
		detail := models.DetailTransaksi{
			IDTransaksi:   transaksi.IDTransaksi,
			IDBuku:        bookID,
			Jumlah:        1,
			StatusKembali: "P",
		}
		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			c.String(http.StatusInternalServerError, "Gagal membuat detail transaksi")
			return
		}

		// Update book stocks
		buku.JumlahBukuTersedia -= 1
		buku.JumlahBukuDipinjam += 1
		if err := tx.Save(&buku).Error; err != nil {
			tx.Rollback()
			c.String(http.StatusInternalServerError, "Gagal memperbarui stok buku")
			return
		}
	}

	tx.Commit()
	c.Redirect(http.StatusSeeOther, "/transaksi")
}

// REST API to find active borrow record for returning book by scanning QR/ISBN
func FindActiveBorrow(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kode QR atau ISBN kosong"})
		return
	}

	var detail models.DetailTransaksi
	// Query detail_transaksi join books to match ISBN/QR and only active ('P') status
	err := config.DB.
		Preload("Buku").
		Table("tb_detail_transaksi").
		Joins("join tb_buku on tb_buku.id_buku = tb_detail_transaksi.id_buku").
		Where("tb_detail_transaksi.status_kembali = ? AND (tb_buku.isbn = ? OR tb_buku.qr = ?)", "P", code, code).
		First(&detail).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku ini tidak sedang dipinjam secara aktif oleh siswa mana pun."})
		return
	}

	// Fetch parent transaksi with Siswa and Admin preloaded
	var transaksi models.Transaksi
	config.DB.Preload("Siswa").Preload("Admin").First(&transaksi, detail.IDTransaksi)

	c.JSON(http.StatusOK, gin.H{
		"detail":    detail,
		"transaksi": transaksi,
	})
}

// Return a specific book detail
func ReturnBuku(c *gin.Context) {
	idDetailStr := c.Param("id_detail")
	idDetail, _ := strconv.Atoi(idDetailStr)

	// Begin GORM Transaction
	tx := config.DB.Begin()

	var detail models.DetailTransaksi
	if err := tx.First(&detail, idDetail).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusNotFound, "Detail transaksi tidak ditemukan")
		return
	}

	if detail.StatusKembali == "K" {
		tx.Rollback()
		c.String(http.StatusBadRequest, "Buku ini sudah dikembalikan!")
		return
	}

	var transaksi models.Transaksi
	if err := tx.First(&transaksi, detail.IDTransaksi).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusNotFound, "Transaksi induk tidak ditemukan")
		return
	}

	// 1. Update detail status
	detail.StatusKembali = "K"
	if err := tx.Save(&detail).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusInternalServerError, "Gagal menyimpan pengembalian")
		return
	}

	// 2. Restore book stocks
	var buku models.Buku
	if err := tx.First(&buku, "id_buku = ?", detail.IDBuku).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusNotFound, "Buku tidak ditemukan")
		return
	}

	buku.JumlahBukuTersedia += 1
	buku.JumlahBukuDipinjam -= 1
	if err := tx.Save(&buku).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusInternalServerError, "Gagal mengupdate stok buku")
		return
	}

	// 3. Update parent Transaksi status
	var totalDetails int64
	var returnedDetails int64
	tx.Model(&models.DetailTransaksi{}).Where("id_transaksi = ?", transaksi.IDTransaksi).Count(&totalDetails)
	tx.Model(&models.DetailTransaksi{}).Where("id_transaksi = ? AND status_kembali = ?", transaksi.IDTransaksi, "K").Count(&returnedDetails)

	if totalDetails == returnedDetails {
		transaksi.Status = "K" // Fully Returned
	} else {
		transaksi.Status = "KS" // Partially Returned
	}

	if err := tx.Save(&transaksi).Error; err != nil {
		tx.Rollback()
		c.String(http.StatusInternalServerError, "Gagal mengupdate status transaksi")
		return
	}

	tx.Commit()
	c.Redirect(http.StatusSeeOther, "/transaksi")
}

// ReportTransaksi renders borrowing and returning reports with dynamic filters and pagination
func ReportTransaksi(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	statusFilter := c.Query("status")

	// Filter base query for stats
	queryStats := config.DB.Model(&models.Transaksi{}).Preload("DetailTransaksi.Buku")

	if startDateStr != "" {
		t, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			queryStats = queryStats.Where("tanggal_pinjam >= ?", t)
		}
	}
	if endDateStr != "" {
		t, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			queryStats = queryStats.Where("tanggal_pinjam < ?", t.Add(24*time.Hour))
		}
	}
	if statusFilter != "" && statusFilter != "all" {
		queryStats = queryStats.Where("status = ?", statusFilter)
	}

	var allTransaksi []models.Transaksi
	queryStats.Find(&allTransaksi)

	// Hitung Ringkasan Statistik Laporan (based on all matching records)
	var totalPeminjaman = len(allTransaksi)
	var totalPengembalian = 0
	var totalSedangDipinjam = 0
	var totalDenda int64 = 0
	var totalTerlambat = 0

	now := time.Now()

	for _, t := range allTransaksi {
		for _, d := range t.DetailTransaksi {
			if d.StatusKembali == "K" {
				totalPengembalian++
			} else {
				totalSedangDipinjam++
				if now.After(t.TglKembali) {
					diffDays := int(now.Sub(t.TglKembali).Hours() / 24)
					if diffDays > 0 {
						totalDenda += int64(diffDays * 1000)
						totalTerlambat++
					}
				}
			}
		}
	}

	// Pagination Setup
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limitStr := c.DefaultQuery("limit", "10") // default report limit: 10
	var limit int
	if limitStr == "all" {
		limit = -1
	} else {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			limit = 10
		}
	}

	var totalRecords int64 = int64(totalPeminjaman)
	
	var totalPages int
	if limit == -1 {
		totalPages = 1
	} else {
		totalPages = int((totalRecords + int64(limit) - 1) / int64(limit))
	}
	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	hasPrev := page > 1
	hasNext := page < totalPages
	prevPage := page - 1
	nextPage := page + 1

	var pages []int
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	// Fetch paginated transactions for table
	queryTable := config.DB.Model(&models.Transaksi{}).Preload("Siswa").Preload("Admin").Preload("DetailTransaksi.Buku")
	if startDateStr != "" {
		t, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			queryTable = queryTable.Where("tanggal_pinjam >= ?", t)
		}
	}
	if endDateStr != "" {
		t, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			queryTable = queryTable.Where("tanggal_pinjam < ?", t.Add(24*time.Hour))
		}
	}
	if statusFilter != "" && statusFilter != "all" {
		queryTable = queryTable.Where("status = ?", statusFilter)
	}

	var transaksi []models.Transaksi
	if limit == -1 {
		queryTable.Order("tanggal_pinjam desc").Find(&transaksi)
	} else {
		offset := (page - 1) * limit
		queryTable.Limit(limit).Offset(offset).Order("tanggal_pinjam desc").Find(&transaksi)
	}

	c.HTML(http.StatusOK, "laporan", gin.H{
		"title":               "Laporan Transaksi Perpustakaan",
		"user":                user,
		"content":             "laporan",
		"transaksi":           transaksi,
		"startDate":           startDateStr,
		"endDate":             endDateStr,
		"statusFilter":        statusFilter,
		"totalPeminjaman":     totalPeminjaman,
		"totalPengembalian":   totalPengembalian,
		"totalSedangDipinjam": totalSedangDipinjam,
		"totalDenda":          totalDenda,
		"totalTerlambat":      totalTerlambat,
		"now":                 now,
		// Pagination parameters
		"page":                page,
		"limit":               limit,
		"limitStr":            limitStr,
		"totalPages":          totalPages,
		"totalRecords":        totalRecords,
		"hasPrev":             hasPrev,
		"hasNext":             hasNext,
		"prevPage":            prevPage,
		"nextPage":            nextPage,
		"pages":               pages,
	})
}

