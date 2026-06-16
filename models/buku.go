package models

type Buku struct {
	IDBuku             string   `gorm:"column:id_buku;primaryKey"`
	ISBN               string   `gorm:"column:isbn"`
	Judul              string   `gorm:"column:judul"`
	Pengarang          string   `gorm:"column:pengarang"`
	Penerbit           string   `gorm:"column:penerbit"`
	TahunTerbit        int      `gorm:"column:tahun_terbit"`
	Stok               int      `gorm:"column:stok"`
	JumlahBukuTersedia int      `gorm:"column:jumlah_buku_tersedia"`
	JumlahBukuDipinjam int      `gorm:"column:jumlah_buku_dipinjam"`
	IDRak              int      `gorm:"column:id_rak"`
	IDKategori         int      `gorm:"column:id_kategori"`
	QR                 string   `gorm:"column:qr"`
	Cover              string   `gorm:"column:cover"`

	Kategori           Kategori `gorm:"foreignKey:IDKategori;references:IDKategori"`
	Rak                Rak      `gorm:"foreignKey:IDRak;references:IDRak"`
}

func (Buku) TableName() string {
	return "tb_buku"
}

type Kategori struct {
	IDKategori   int    `gorm:"column:id_kategori;primaryKey;autoIncrement"`
	NamaKategori string `gorm:"column:nama_kategori"`
}

func (Kategori) TableName() string {
	return "tb_kategori"
}

type Rak struct {
	IDRak   int    `gorm:"column:id_rak;primaryKey;autoIncrement"`
	NamaRak string `gorm:"column:nama_rak"`
	Lokasi  string `gorm:"column:lokasi"`
}

func (Rak) TableName() string {
	return "tb_rak"
}
