package models

import "gorm.io/gorm"

// User 用户表
type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"` // 任何响应都不外泄密码哈希
	Email    string `gorm:"unique;not null" json:"email"`
}

// Post 文章表
type Post struct {
	gorm.Model
	Title   string `gorm:"not null" json:"title"`
	Content string `gorm:"not null" json:"content"`
	UserID  uint   `json:"userId"`
	User    User   `json:"user"`
}

// Comment 评论表
type Comment struct {
	gorm.Model
	Content string `gorm:"not null" json:"content"`
	UserID  uint   `json:"userId"`
	User    User   `json:"user"`
	PostID  uint   `json:"postId"`
	Post    Post   `json:"-"` // 序列化评论时不嵌套整篇文章
}
