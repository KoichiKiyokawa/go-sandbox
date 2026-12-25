package dbmodel

type Post struct {
	ID       int `gorm:"primaryKey"`
	Title    string
	Content  string
	AuthorID int `gorm:"index"`
}
