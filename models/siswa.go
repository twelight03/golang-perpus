package models

type Siswa struct {
	IDSiswa      int    `gorm:"column:id_siswa;primaryKey"`
	NIS          string `gorm:"column:nis"`
	NamaSiswa    string `gorm:"column:nama"`
	JenisKelamin string `gorm:"column:jenis_kelamin"`
	Kelas        string `gorm:"column:kelas"`
	Alamat       string `gorm:"column:alamat"`
	Foto         string `gorm:"column:foto"`
}

func (Siswa) TableName() string {
	return "tb_siswa"
}