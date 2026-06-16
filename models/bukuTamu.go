package models

import "time"

type BukuTamu struct {
	IDTamu    int       `gorm:"column:id_tamu;primaryKey;autoIncrement"`
	Tanggal   time.Time `gorm:"column:tanggal"`
	Nama      string    `gorm:"column:nama;type:varchar(100)"`
	Instansi  string    `gorm:"column:instansi;type:varchar(100)"`
	Keperluan string    `gorm:"column:keperluan;type:text"`
}

func (BukuTamu) TableName() string {
	return "tb_buku_tamu"
}
