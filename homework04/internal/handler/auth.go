package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"homework04/internal/middleware"
	"homework04/internal/models"
)

// AuthHandler 处理注册与登录
type AuthHandler struct {
	db  *gorm.DB
	jwt *middleware.JWT
}

func NewAuthHandler(db *gorm.DB, jwt *middleware.JWT) *AuthHandler {
	return &AuthHandler{db: db, jwt: jwt}
}

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Regist 注册新用户，密码 bcrypt 加密存储；用户名或邮箱重复返回 409
func (h *AuthHandler) Regist(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var count int64
	h.db.Model(&models.User{}).Where("username = ? OR email = ?", req.Username, req.Email).Count(&count)
	if count > 0 {
		slog.Warn("register failed: duplicate user", "username", req.Username)
		c.JSON(http.StatusConflict, gin.H{"error": "username or email already exists"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("hash password failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{Username: req.Username, Password: string(hashedPassword), Email: req.Email}
	if err := h.db.Create(&user).Error; err != nil {
		slog.Error("create user failed", "err", err, "username", req.Username)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	slog.Info("user registered", "id", user.ID, "username", user.Username)
	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user":    gin.H{"id": user.ID, "username": user.Username},
	})
}

// Login 校验用户名密码，成功签发 24 小时有效的 JWT
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var storedUser models.User
	if err := h.db.Where("username = ?", req.Username).First(&storedUser).Error; err != nil {
		slog.Warn("login failed: user not found", "username", req.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(req.Password)); err != nil {
		slog.Warn("login failed: wrong password", "username", req.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	tokenString, err := h.jwt.GenerateToken(storedUser.ID, storedUser.Username)
	if err != nil {
		slog.Error("generate token failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	slog.Info("user logged in", "id", storedUser.ID, "username", storedUser.Username)
	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
		"user":  gin.H{"id": storedUser.ID, "username": storedUser.Username},
	})
}
