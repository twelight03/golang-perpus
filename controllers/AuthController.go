package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {

	username := c.PostForm("username")
	password := c.PostForm("password")

	var admin models.Admin

	// Cari username
	config.DB.Table("tb_admin").
		Where("username = ?", username).
		First(&admin)

	// jika username tidak ditemukan
	if admin.IDAdmin == 0 {

		c.HTML(http.StatusOK, "login.html", gin.H{
			"error": "Username atau Password salah",
		})

		return
	}

	// compare bcrypt password
	err := bcrypt.CompareHashAndPassword(
		[]byte(admin.Password),
		[]byte(password),
	)

	// jika password salah
	if err != nil {

		c.HTML(http.StatusOK, "login.html", gin.H{
			"error": "Username atau Password salah",
		})

		return
	}

	// SESSION
	session := sessions.Default(c)
	session.Set("id_admin", admin.IDAdmin)
	session.Set("user", admin.Nama)
	session.Set("username", admin.Username)
	session.Save()

	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func Dashboard(c *gin.Context) {

	session := sessions.Default(c)

	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var totalBuku int64
	var totalSiswa int64
	var totalTransaksi int64
	var totalTamu int64

	config.DB.Table("tb_buku").Count(&totalBuku)
	config.DB.Table("tb_siswa").Count(&totalSiswa)
	config.DB.Table("tb_transaksi").Count(&totalTransaksi)
	config.DB.Table("tb_buku_tamu").Count(&totalTamu)

	// Fetch daily data for the last 30 days for charts
	var borrowingCounts []int
	var guestCounts []int
	var chartLabels []string

	now := time.Now()
	for i := 29; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		startOfDay := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
		endOfDay := time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 999999999, day.Location())

		var countTrans int64
		config.DB.Table("tb_transaksi").Where("tanggal_pinjam >= ? AND tanggal_pinjam <= ?", startOfDay, endOfDay).Count(&countTrans)
		borrowingCounts = append(borrowingCounts, int(countTrans))

		var countGuest int64
		config.DB.Table("tb_buku_tamu").Where("tanggal >= ? AND tanggal <= ?", startOfDay, endOfDay).Count(&countGuest)
		guestCounts = append(guestCounts, int(countGuest))

		chartLabels = append(chartLabels, day.Format("02 Jan"))
	}

	labelsJSON, _ := json.Marshal(chartLabels)
	borrowingsJSON, _ := json.Marshal(borrowingCounts)
	guestsJSON, _ := json.Marshal(guestCounts)

	c.HTML(http.StatusOK, "dashboard", gin.H{
		"user":            user,
		"title":           "Dashboard",
		"content":         "dashboard",
		"totalBuku":       totalBuku,
		"totalSiswa":      totalSiswa,
		"totalTransaksi":  totalTransaksi,
		"totalTamu":       totalTamu,
		"chartLabels":    string(labelsJSON),
		"chartBorrowings": string(borrowingsJSON),
		"chartGuests":     string(guestsJSON),
	})
}

func Logout(c *gin.Context) {

	session := sessions.Default(c)

	session.Clear()
	session.Save()

	c.Redirect(http.StatusSeeOther, "/")
}