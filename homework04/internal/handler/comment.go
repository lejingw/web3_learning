package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework04/internal/models"
)

// CommentHandler 评论创建与列表
type CommentHandler struct {
	db *gorm.DB
}

func NewCommentHandler(db *gorm.DB) *CommentHandler {
	return &CommentHandler{db: db}
}

type commentReq struct {
	Content string `json:"content" binding:"required"`
}

// Create 对指定文章发表评论（需认证）
func (h *CommentHandler) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	postID, ok := parseID(c)
	if !ok {
		return
	}

	// 校验文章存在
	var post models.Post
	if err := h.db.First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		slog.Error("load post failed", "err", err, "postID", postID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	var req commentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comment := models.Comment{Content: req.Content, UserID: userID, PostID: postID}
	if err := h.db.Create(&comment).Error; err != nil {
		slog.Error("create comment failed", "err", err, "postID", postID, "userID", userID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	var created models.Comment
	h.db.Preload("User").First(&created, comment.ID)
	c.JSON(http.StatusCreated, created)
}

// List 某文章的全部评论（公开，按创建时间正序）
func (h *CommentHandler) List(c *gin.Context) {
	postID, ok := parseID(c)
	if !ok {
		return
	}

	var post models.Post
	if err := h.db.First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		slog.Error("load post failed", "err", err, "postID", postID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list comments"})
		return
	}

	var comments []models.Comment
	if err := h.db.Preload("User").Where("post_id = ?", postID).Order("created_at ASC").Find(&comments).Error; err != nil {
		slog.Error("list comments failed", "err", err, "postID", postID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list comments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": len(comments), "comments": comments})
}
