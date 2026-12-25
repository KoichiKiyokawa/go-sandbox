package dbmodel

type User struct {
	ID    int `gorm:"primaryKey"`
	Name  string
	Email string `gorm:"unique"`
	Posts []Post `gorm:"foreignKey:AuthorID"`
}
