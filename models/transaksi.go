package models

import "time"

type Transaksi struct {
	IDTransaksi   int       `gorm:"column:id_transaksi;primaryKey;autoIncrement"`
	IDSiswa       int       `gorm:"column:id_siswa"`
	IDAdmin       int       `gorm:"column:id_admin"`
	TanggalPinjam time.Time `gorm:"column:tanggal_pinjam"`
	TglKembali    time.Time `gorm:"column:tgl_kembali"`
	Status        string    `gorm:"column:status"` // 'P' = Pinjam, 'K' = Kembali, 'KS' = Kembali Sebagian

	// Relasi GORM
	Siswa           Siswa             `gorm:"foreignKey:IDSiswa;references:IDSiswa"`
	Admin           Admin             `gorm:"foreignKey:IDAdmin;references:IDAdmin"`
	DetailTransaksi []DetailTransaksi `gorm:"foreignKey:IDTransaksi;references:IDTransaksi"`
}

func (Transaksi) TableName() string {
	return "tb_transaksi"
}

type DetailTransaksi struct {
	IDDetail      int    `gorm:"column:id_detail;primaryKey;autoIncrement"`
	IDTransaksi   int    `gorm:"column:id_transaksi"`
	IDBuku        string `gorm:"column:id_buku"`
	Jumlah        int    `gorm:"column:jumlah"`
	StatusKembali string `gorm:"column:status_kembali"` // 'P' = Pinjam, 'K' = Kembali

	// Relasi GORM
	Buku Buku `gorm:"foreignKey:IDBuku;references:IDBuku"`
}

func (DetailTransaksi) TableName() string {
	return "tb_detail_transaksi"
}
