package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework04/internal/handler"
	"homework04/internal/middleware"
)

// New 组装全部路由
func New(db *gorm.DB, token *middleware.JWT) *gin.Engine {
	r := gin.Default()

	authHandler := handler.NewAuthHandler(db, token)
	postHandler := handler.NewPostHandler(db)
	commentHandler := handler.NewCommentHandler(db)

	// ========== 公开路由 ==========
	r.POST("/api/regist", authHandler.Regist)
	r.POST("/api/login", authHandler.Login)
	r.GET("/api/posts", postHandler.List)
	r.GET("/api/posts/:id", postHandler.Get)
	r.GET("/api/posts/:id/comments", commentHandler.List)

	// ========== 需要认证的路由 ==========
	api := r.Group("/api")
	api.Use(token.AuthRequired())
	{
		api.POST("/posts", postHandler.Create)
		api.PUT("/posts/:id", postHandler.Update)
		api.DELETE("/posts/:id", postHandler.Delete)
		api.POST("/posts/:id/comments", commentHandler.Create)
	}

	return r
}
