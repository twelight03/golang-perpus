package render

import (
	"github.com/gin-contrib/multitemplate"
)

func LoadTemplates() multitemplate.Renderer {

	r := multitemplate.NewRenderer()

	// DASHBOARD
	r.AddFromFiles(
		"dashboard",
		"templates/index.html",
		"templates/dashboard.html",
	)

	r.AddFromFiles(
		"siswa",
		"templates/index.html",
		"templates/siswa.html",
	)

	r.AddFromFiles(
		"buku",
		"templates/index.html",
		"templates/buku.html",
	)

	r.AddFromFiles(
		"kategori",
		"templates/index.html",
		"templates/kategori.html",
	)

	r.AddFromFiles(
		"rak",
		"templates/index.html",
		"templates/rak.html",
	)

	r.AddFromFiles(
		"admin",
		"templates/index.html",
		"templates/admin.html",
	)

	r.AddFromFiles(
		"transaksi",
		"templates/index.html",
		"templates/transaksi.html",
	)

	r.AddFromFiles(
		"laporan",
		"templates/index.html",
		"templates/laporan.html",
	)

	r.AddFromFiles(
		"profile",
		"templates/index.html",
		"templates/profile.html",
	)

	// BUKU TAMU
	r.AddFromFiles(
		"buku_tamu_public.html",
		"templates/buku_tamu_public.html",
	)
	r.AddFromFiles(
		"katalog_public.html",
		"templates/katalog_public.html",
	)
	r.AddFromFiles(
		"buku_tamu_admin",
		"templates/index.html",
		"templates/buku_tamu_admin.html",
	)
	r.AddFromFiles(
		"buku_tamu_edit",
		"templates/index.html",
		"templates/buku_tamu_edit.html",
	)

	// LOGIN
	r.AddFromFiles(
		"login.html",
		"templates/login.html",
	)

	return r
}