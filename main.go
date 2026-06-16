package main

import (
	"net/http"

	"project-golang-perpus/config"
	"project-golang-perpus/controllers"
	"project-golang-perpus/render"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {

	// INIT GIN
	r := gin.Default()

	// CONNECT DATABASE
	config.ConnectDB()

	// SESSION
	store := cookie.NewStore([]byte("secret"))
	r.Use(sessions.Sessions("mysession", store))

	// STATIC FILE
	r.Static("/static", "./static")

	// HTML RENDER
	r.HTMLRender = render.LoadTemplates()

	/*
		---------------- LOGIN PAGE ----------------
	*/
	r.GET("/", func(c *gin.Context) {

		session := sessions.Default(c)
		user := session.Get("user")

		// jika sudah login redirect ke dashboard
		if user != nil {
			c.Redirect(http.StatusSeeOther, "/dashboard")
			return
		}

		c.HTML(http.StatusOK, "login.html", nil)
	})

	/*
		---------------- LOGIN PROCESS ----------------
	*/
	r.POST("/login", controllers.Login)

	/*
		---------------- DASHBOARD ----------------
	*/
	r.GET("/dashboard", controllers.Dashboard)

	/*
		---------------- LOGOUT ----------------
	*/
	r.GET("/logout", controllers.Logout)

	/*
		---------------- SISWA ----------------
	*/
	r.GET("/siswa", controllers.Siswa)
	r.POST("/siswa/store", controllers.StoreSiswa)
	r.GET("/siswa/delete/:id", controllers.DeleteSiswa)
	r.GET("/siswa/edit/:id", controllers.EditSiswa)
	r.POST("/siswa/update", controllers.UpdateSiswa)
	r.GET("/siswa/detail/:id", controllers.GetSiswa)

	/*
		---------------- BUKU ----------------
	*/
	r.GET("/buku", controllers.Buku)
	r.POST("/buku/store", controllers.StoreBuku)
	r.GET("/buku/delete/:id", controllers.DeleteBuku)
	r.GET("/buku/edit/:id", controllers.EditBuku)
	r.POST("/buku/update", controllers.UpdateBuku)

	/*
		---------------- KATEGORI ----------------
	*/
	r.GET("/kategori", controllers.Kategori)
	r.POST("/kategori/store", controllers.StoreKategori)
	r.GET("/kategori/delete/:id", controllers.DeleteKategori)
	r.GET("/kategori/edit/:id", controllers.EditKategori)
	r.POST("/kategori/update", controllers.UpdateKategori)

	/*
		---------------- RAK ----------------
	*/
	r.GET("/rak", controllers.Rak)
	r.POST("/rak/store", controllers.StoreRak)
	r.GET("/rak/delete/:id", controllers.DeleteRak)
	r.GET("/rak/edit/:id", controllers.EditRak)
	r.POST("/rak/update", controllers.UpdateRak)

	/*
		---------------- ADMIN ----------------
	*/
	r.GET("/admin", controllers.Admin)
	r.POST("/admin/store", controllers.StoreAdmin)
	r.GET("/admin/delete/:id", controllers.DeleteAdmin)
	r.GET("/admin/edit/:id", controllers.EditAdmin)
	r.POST("/admin/update", controllers.UpdateAdmin)

	/*
		---------------- TRANSAKSI ----------------
	*/
	r.GET("/transaksi", controllers.Transaksi)
	r.GET("/transaksi/scan-qr", controllers.ScanBukuQR)
	r.GET("/transaksi/check-quota/:id_siswa", controllers.CheckSiswaQuota)
	r.GET("/transaksi/find-active-borrow", controllers.FindActiveBorrow)
	r.POST("/transaksi/store", controllers.StoreTransaksi)
	r.POST("/transaksi/return/:id_detail", controllers.ReturnBuku)
	r.GET("/transaksi/report", controllers.ReportTransaksi)

	/*
		---------------- KATALOG PUBLIC ----------------
	*/
	r.GET("/katalog", controllers.KatalogPublic)

	/*
		---------------- BUKU TAMU ----------------
	*/
	r.GET("/buku-tamu", controllers.BukuTamuPublic)
	r.POST("/buku-tamu/store", controllers.StoreBukuTamuPublic)
	r.GET("/admin/buku-tamu", controllers.BukuTamuAdmin)
	r.POST("/admin/buku-tamu/store", controllers.StoreBukuTamuAdmin)
	r.GET("/admin/buku-tamu/edit/:id", controllers.EditBukuTamuAdmin)
	r.POST("/admin/buku-tamu/update", controllers.UpdateBukuTamuAdmin)
	r.GET("/admin/buku-tamu/delete/:id", controllers.DeleteBukuTamuAdmin)

	/*
		---------------- PROFILE ----------------
	*/
	r.GET("/profile", controllers.Profile)
	r.POST("/profile/update", controllers.UpdateProfile)

	/*
		---------------- START SERVER ----------------
	*/
	r.Run(":8080")
}