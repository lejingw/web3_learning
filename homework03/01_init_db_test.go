package basic

import (
	testutil "homework03/utils"
	"testing"

	"gorm.io/gorm"
)

type Comment struct {
	ID     uint   `gorm:"primaryKey"`
	Text   string `gorm:"size:255"`
	PostID uint
}

type Post struct {
	ID       uint   `gorm:"primaryKey"`
	Title    string `gorm:"size:255"`
	UserID   uint
	Comments []Comment `gorm:"foreignKey:PostID"` // 一篇文章有多条评论

	CommentStatus string // 评论状态：评论全部删除后由 Comment 的 AfterDelete 钩子置为"无评论"
}

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:255"`
	Age   int
	Posts []Post `gorm:"foreignKey:UserID"` // 一个用户有多篇文章

	PostCount int // 文章数量统计，由 Post 的 AfterCreate 钩子维护
}

func initDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.NewTestDB(t, "test.db")
	if err := db.AutoMigrate(&User{}, &Post{}, &Comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

func TestModel(t *testing.T) {
	initDB(t)
}
