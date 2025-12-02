package model

type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username" gorm:"uniqueIndex"`
	Password string `json:"-"`
	Role     string `json:"role"` // เช่น "user", "admin"
	Books    []Book `json:"books" gorm:"foreignKey:UserID"`
}
