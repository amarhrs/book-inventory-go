package models

type Books struct {
	ID          uint   `json:"id" form:"id" gorm:"primaryKey"`
	Title       string `json:"title" form:"title"`
	Author      string `json:"author" form:"author"`
	Description string `json:"description" form:"description"`
	Stock       int    `json:"stock" form:"stock"`
}

type User struct {
	ID       uint   `json:"id" form:"id" gorm:"primaryKey"`
	Username string `json:"username" form:"username"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

const (
	SECRET = "secret"
)
