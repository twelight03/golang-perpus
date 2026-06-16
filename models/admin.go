package models

type Admin struct {
	IDAdmin  int    `gorm:"column:id_admin;primaryKey;autoIncrement"`
	Nama     string `gorm:"column:nama"`
	Role     int    `gorm:"column:role"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
}

func (Admin) TableName() string {
	return "tb_admin"
}
