package basic

import (
	"testing"

	"gorm.io/gorm"
)

/*
  默认规则是「结构体名 → snake_case → 复数」（Post → posts），但有三个开关能改变它：

  // 1. 模型上覆盖（优先级最高）
  func (Post) TableName() string { return "t_post" }

  // 2. 全局命名策略（你 testutil 里配了这个）
  NamingStrategy: schema.NamingStrategy{
      TablePrefix:   "app_",     // → app_posts
      SingularTable: true,       // → post（不复数）
  }

  // 3. 查询时临时指定
  db.Table("my_posts").Find(...)
*/

// AfterDelete 钩子：评论删除后，检查所属文章的剩余评论数，
// 若已清零，则把文章的评论状态更新为"无评论"。
// 两点说明：
//  1. 用 AfterDelete 而非 BeforeDelete：钩子在 DELETE 之后执行，
//     此时经 tx 计数看到的就是"删完之后"的真实剩余数，无需手动 -1；
//  2. 同样用 tx 执行：计数与状态更新都在本次删除的同一事务内，
//     删除回滚则它们一并作废。注意 c.PostID 必须有值——
//     所以删除时要传"完整加载的 Comment 结构体"，不能只带主键条件。
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	var n int64
	if err := tx.Model(&Comment{}).
		Where("post_id = ?", c.PostID).
		Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return tx.Model(&Post{}).
			Where("id = ?", c.PostID).
			Update("comment_status", "无评论").Error
	}
	return nil
}

// AfterCreate 钩子：文章插入成功后，在同一事务内自动给作者的文章数 +1。
// 注意两点：
//  1. 必须用参数 tx（当前语句所在事务），而不是外部 db —— 文章插入和计数更新
//     同生共死，任一失败整体回滚；
//  2. 用 gorm.Expr 让数据库执行 post_count = post_count + 1，
//     原子自增，避免"先读后写"的并发丢失更新（类比 homework02 的原子计数器）。
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		Update("post_count", gorm.Expr("post_count + ?", 1)).
		Error
}

// 验证 Post 的 AfterCreate 钩子能自动维护 User.PostCount
func TestPostCountHook(t *testing.T) {
	db := initDB(t)
	seed(t, db)

	// 测试要可重复执行：先清掉旧的 Carol/Dave（Select("Posts") 连同其文章一起删）
	for _, name := range []string{"Carol", "Dave"} {
		var old User
		if err := db.Where("name = ?", name).First(&old).Error; err == nil {
			if err := db.Select("Posts").Delete(&old).Error; err != nil {
				t.Fatalf("cleanup %s: %v", name, err)
			}
		}
	}

	// 场景一：用户先建好（post_count 应为 0），再逐篇创建文章，钩子应 0 → 1 → 2
	carol := User{Name: "Carol", Age: 30}
	if err := db.Create(&carol).Error; err != nil {
		t.Fatalf("create carol: %v", err)
	}

	// 每次都要用全新的 User 变量接收：结构体里残留非零主键时，
	// GORM 会把它追加为查询条件（WHERE id = ? AND id = ?），导致查不到
	reload := func(id uint) User {
		var u User
		if err := db.First(&u, id).Error; err != nil {
			t.Fatalf("reload user %d: %v", id, err)
		}
		return u
	}

	t.Logf("carol created, post_count=%d", reload(carol.ID).PostCount)

	for i, title := range []string{"Carol 第一篇", "Carol 第二篇"} {
		if err := db.Create(&Post{Title: title, UserID: carol.ID}).Error; err != nil {
			t.Fatalf("create post %q: %v", title, err)
		}
		t.Logf("after %d post(s): post_count=%d", i+1, reload(carol.ID).PostCount)
	}
	if got := reload(carol.ID).PostCount; got != 2 {
		t.Fatalf("expected carol post_count=2, got %d", got)
	}

	// 场景二：级联创建（用户带文章一起建），关联的 Post 同样会触发钩子
	dave := User{Name: "Dave", Age: 40, Posts: []Post{{Title: "Dave 第一篇"}}}
	if err := db.Create(&dave).Error; err != nil {
		t.Fatalf("create dave: %v", err)
	}
	if got := reload(dave.ID).PostCount; got != 1 {
		t.Fatalf("expected dave post_count=1, got %d", got)
	}
	t.Logf("dave created with 1 nested post, post_count=%d", reload(dave.ID).PostCount)
}

// 验证 Comment 的 AfterDelete 钩子能自动维护 Post.CommentStatus
func TestCommentDeleteHook(t *testing.T) {
	db := initDB(t)
	seed(t, db)

	// 可重复执行：清掉旧的 Eve/Frank 及其文章、评论（批量删除不走钩子，正好适合清理）
	for _, name := range []string{"Eve", "Frank"} {
		var old User
		if err := db.
			Preload("Posts.Comments").
			Where("name = ?", name).First(&old).Error; err == nil {
			for _, p := range old.Posts {
				if err := db.Where("post_id = ?", p.ID).Delete(&Comment{}).Error; err != nil {
					t.Fatalf("cleanup comments of %s: %v", name, err)
				}
				if err := db.Delete(&p).Error; err != nil {
					t.Fatalf("cleanup post of %s: %v", name, err)
				}
			}
			if err := db.Delete(&old).Error; err != nil {
				t.Fatalf("cleanup %s: %v", name, err)
			}
		}
	}

	reloadPost := func(id uint) Post {
		var p Post
		if err := db.First(&p, id).Error; err != nil {
			t.Fatalf("reload post %d: %v", id, err)
		}
		return p
	}

	// 场景一：逐条删除（结构体带主键 → 钩子触发），
	// 删到剩下 0 条时，文章状态应变为"无评论"
	eve := User{Name: "Eve", Age: 28, Posts: []Post{{
		Title: "Eve 的帖子", Comments: []Comment{{Text: "沙发"}, {Text: "板凳"}},
	}}}
	if err := db.Create(&eve).Error; err != nil {
		t.Fatalf("create eve: %v", err)
	}

	postID := eve.Posts[0].ID
	for i, c := range eve.Posts[0].Comments {
		if err := db.Delete(&c).Error; err != nil {
			t.Fatalf("delete comment[%d]: %v", c.ID, err)
		}
		t.Logf("deleted %d comment(s), status=%q", i+1, reloadPost(postID).CommentStatus)
	}
	if got := reloadPost(postID).CommentStatus; got != "无评论" {
		t.Fatalf("expected status %q, got %q", "无评论", got)
	}

	// 场景二：批量删除（条件里没有主键）时，钩子仍会被调用，
	// 但传入的是零值 Comment（PostID=0）——生成的 UPDATE 匹配不到任何行，
	// 状态更新形同虚设（verbose 日志里能看到一条 rows:0 的 UPDATE ... WHERE id = 0）。
	// 结论：批量删除后要么显式重算状态，要么先查出评论再逐条删。
	frank := User{Name: "Frank", Age: 35, Posts: []Post{{
		Title: "Frank 的帖子", Comments: []Comment{{Text: "唯一一条"}},
	}}}
	if err := db.Create(&frank).Error; err != nil {
		t.Fatalf("create frank: %v", err)
	}
	if err := db.Where("post_id = ?", frank.Posts[0].ID).Delete(&Comment{}).Error; err != nil {
		t.Fatalf("batch delete comments: %v", err)
	}
	var remain int64
	if err := db.Model(&Comment{}).Where("post_id = ?", frank.Posts[0].ID).Count(&remain).Error; err != nil {
		t.Fatalf("count remaining: %v", err)
	}
	t.Logf("batch delete: remaining=%d, status=%q ← 钩子拿到零值结构体，状态没更新",
		remain, reloadPost(frank.Posts[0].ID).CommentStatus)
}
