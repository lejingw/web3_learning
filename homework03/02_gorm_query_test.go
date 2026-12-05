package basic

import (
	"testing"

	"gorm.io/gorm"
)

func TestQuery(t *testing.T) {
	db := initDB(t)

	seed(t, db)

	// 方式一：从用户出发，嵌套 Preload 一次查出 用户 -> 文章 -> 评论
	var user User
	if err := db.
		Preload("Posts").          // 用户的 所有文章
		Preload("Posts.Comments"). // 每篇文章的 所有评论
		First(&user, "name = ?", "Alice").Error; err != nil {
		t.Fatalf("query user with posts and comments: %v", err)
	}

	t.Logf("user %s has %d posts:", user.Name, len(user.Posts))
	for _, p := range user.Posts {
		t.Logf("  post[%d] %q, %d comments:", p.ID, p.Title, len(p.Comments))
		for _, c := range p.Comments {
			t.Logf("    comment[%d] %q", c.ID, c.Text)
		}
	}

	// 方式二：只查该用户的文章列表 + 各自的评论
	var posts []Post
	if err := db.
		Preload("Comments").
		Where("user_id = ?", user.ID).
		Find(&posts).Error; err != nil {
		t.Fatalf("query posts with comments: %v", err)
	}

	t.Logf("query by user_id got %d posts", len(posts))
}

// 查询评论数量最多的文章：
// LEFT JOIN 保证没有评论的文章也参与统计（计数为 0），
// GROUP BY + COUNT 算出每篇文章的评论数，再排序取第一名
func TestTopCommentedPost(t *testing.T) {
	db := initDB(t)
	seed(t, db)

	// 嵌入 Post 承接 posts.* 的所有字段，额外多一个评论计数字段
	type topPost struct {
		Post
		CommentCount int64 `gorm:"column:comment_count"`
	}

	var res topPost
	if err := db.Model(&Post{}).
		Select("posts.*, COUNT(comments.id) AS comment_count"). // posts.* -- 按主键分组 = 按整行分组
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id").
		Order("comment_count DESC, posts.id ASC"). // id 做次级排序，评论数并列时结果稳定
		Limit(1).
		Scan(&res).Error; err != nil {
		t.Fatalf("query top commented post: %v", err)
	}

	t.Logf("top post: post[%d] %q (user_id=%d), %d comments",
		res.ID, res.Title, res.UserID, res.CommentCount)
}

// seed 幂等地写入演示数据（DB 文件在多次测试之间持久存在）
func seed(t *testing.T, db *gorm.DB) {
	t.Helper()

	var n int64
	if err := db.Model(&User{}).Where("name = ?", "Alice").Count(&n).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if n > 0 {
		return
	}

	users := []User{
		{
			Name: "Alice", Age: 20,
			Posts: []Post{
				{Title: "Go 并发编程", Comments: []Comment{
					{Text: "写得真好"},
					{Text: "学到了"},
				}},
				{Title: "Gorm 入门", Comments: []Comment{
					{Text: "期待下一篇"},
				}},
			},
		},
		{
			Name: "Bob", Age: 25,
			Posts: []Post{
				{Title: "Bob 的游记", Comments: []Comment{
					{Text: "照片真美"},
				}},
			},
		},
	}
	// Create 会按关联关系级联插入 posts 和 comments，并自动回填外键
	if err := db.Create(&users).Error; err != nil {
		t.Fatalf("seed data: %v", err)
	}
}
