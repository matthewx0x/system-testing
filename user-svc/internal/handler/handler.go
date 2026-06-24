package handler

import (
	"errors"
	"net/http"
	"strings"

	"system-demo/user-svc/internal/model"
	"system-demo/user-svc/internal/store"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	users *store.UserStore
}

func New(users *store.UserStore) *Handler {
	return &Handler{users: users}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type errorReply struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type userReply struct {
	Data model.User `json:"data"`
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.health)
	r.POST("/internal/login", h.login)
	r.GET("/internal/users/:id", h.getUserByID)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorReply{
			Message: "Invalid request body",
			Code:    http.StatusBadRequest,
		})
		return
	}

	doc, err := h.users.FindByEmail(c.Request.Context(), strings.TrimSpace(req.Email))
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusUnauthorized, errorReply{
			Message: "Invalid email or password",
			Code:    http.StatusUnauthorized,
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorReply{
			Message: "Internal server error",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(doc.HashedPassword), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, errorReply{
			Message: "Invalid email or password",
			Code:    http.StatusUnauthorized,
		})
		return
	}

	c.JSON(http.StatusOK, userReply{Data: doc.ToPublic()})
}

func (h *Handler) getUserByID(c *gin.Context) {
	id := c.Param("id")
	doc, err := h.users.FindByID(c.Request.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, errorReply{
			Message: "User not found",
			Code:    http.StatusNotFound,
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorReply{
			Message: "Internal server error",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, userReply{Data: doc.ToPublic()})
}
