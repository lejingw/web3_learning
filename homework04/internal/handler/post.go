package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework04/internal/models"
)

// PostHandler 文章 CRUD
type PostHandler struct {
	db *gorm.DB
}

func NewPostHandler(db *gorm.DB) *PostHandler {
	return &PostHandler{db: db}
}

type postReq struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// parseID 解析路径参数 id，非法时直接回写 400 并返回 false
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return uint(id), true
}

// Create 创建文章（需认证，作者为当前用户）
func (h *PostHandler) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req postReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post := models.Post{Title: req.Title, Content: req.Content, UserID: userID}
	if err := h.db.Create(&post).Error; err != nil {
		slog.Error("create post failed", "err", err, "userID", userID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	var created models.Post
	h.db.Preload("User").First(&created, post.ID)
	c.JSON(http.StatusCreated, created)
}

// List 文章列表（公开，分页 ?page=1&page_size=10，按创建时间倒序）
func (h *PostHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var total int64
	if err := h.db.Model(&models.Post{}).Count(&total).Error; err != nil {
		slog.Error("count posts failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list posts"})
		return
	}

	var posts []models.Post
	if err := h.db.Preload("User").Order("created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&posts).Error; err != nil {
		slog.Error("list posts failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list posts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": total, "page": page, "page_size": pageSize, "posts": posts})
}

// Get 文章详情（公开）
func (h *PostHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var post models.Post
	if err := h.db.Preload("User").First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		slog.Error("get post failed", "err", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get post"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// Update 更新文章（需认证，仅作者本人）
func (h *PostHandler) Update(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	id, ok := parseID(c)
	if !ok {
		return
	}

	var post models.Post
	if err := h.db.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		slog.Error("load post failed", "err", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}

	// 仅作者可更新
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "only the author can update this post"})
		return
	}

	var req postReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.Title = req.Title
	post.Content = req.Content
	if err := h.db.Save(&post).Error; err != nil {
		slog.Error("update post failed", "err", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}

	var updated models.Post
	h.db.Preload("User").First(&updated, post.ID)
	c.JSON(http.StatusOK, updated)
}

// Delete 删除文章（需认证，仅作者本人，gorm 软删除）
func (h *PostHandler) Delete(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	id, ok := parseID(c)
	if !ok {
		return
	}

	var post models.Post
	if err := h.db.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		slog.Error("load post failed", "err", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}

	// 仅作者可删除
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "only the author can delete this post"})
		return
	}

	if err := h.db.Delete(&post).Error; err != nil {
		slog.Error("delete post failed", "err", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}
	slog.Info("post deleted", "id", id, "userID", userID)
	c.JSON(http.StatusOK, gin.H{"message": "post deleted successfully"})
}
