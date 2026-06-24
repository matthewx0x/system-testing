package handler

import (
	"errors"
	"net/http"
	"strings"

	"system-demo/gateway/internal/auth"
	"system-demo/gateway/internal/client"
	"system-demo/gateway/internal/model"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	users  *client.UserSvcClient
	tokens *auth.TokenManager
}

func New(users *client.UserSvcClient, tokens *auth.TokenManager) *Handler {
	return &Handler{users: users, tokens: tokens}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.health)
	r.POST("/api/v1/account/login", h.login)
	r.GET("/api/v1/account/myself", h.requireSession(), h.myself)
	r.POST("/api/v1/account/logout", h.requireSession(), h.logout)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorReply{
			Message: "Invalid request body",
			Code:    http.StatusBadRequest,
		})
		return
	}

	user, status, err := h.users.Login(c.Request.Context(), strings.TrimSpace(req.Email), req.Password)
	if err != nil {
		if status == http.StatusUnauthorized {
			c.JSON(http.StatusUnauthorized, model.ErrorReply{
				Message: "Invalid email or password",
				Code:    http.StatusUnauthorized,
			})
			return
		}
		if status == http.StatusBadRequest {
			c.JSON(http.StatusBadRequest, model.ErrorReply{
				Message: "Invalid request body",
				Code:    http.StatusBadRequest,
			})
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorReply{
			Message: "Internal server error",
			Code:    http.StatusBadGateway,
		})
		return
	}

	token, err := h.tokens.Issue(user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorReply{
			Message: "Internal server error",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	maxAge := int(h.tokens.Lifetime().Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.CookieName, token, maxAge, "/", "", false, true)

	c.JSON(http.StatusOK, model.LoginReply{
		Data: struct {
			User             model.User `json:"user"`
			SessionTimeoutMs int64      `json:"sessionTimeoutMs"`
		}{
			User:             user,
			SessionTimeoutMs: h.tokens.LifetimeMs(),
		},
	})
}

func (h *Handler) myself(c *gin.Context) {
	claims := sessionClaims(c)

	user, err := h.users.GetUserByID(c.Request.Context(), claims.Subject)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorReply{
			Message: "Login unauthenticated",
			Code:    http.StatusUnauthorized,
		})
		return
	}

	c.JSON(http.StatusOK, model.MyselfReply{Data: user})
}

func (h *Handler) logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.CookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, model.LogoutReply{Data: nil})
}

func (h *Handler) requireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(auth.CookieName)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorReply{
				Message: "Login unauthenticated",
				Code:    http.StatusUnauthorized,
			})
			return
		}

		claims, err := h.tokens.Parse(token)
		if errors.Is(err, auth.ErrInvalidToken) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorReply{
				Message: "Login unauthenticated",
				Code:    http.StatusUnauthorized,
			})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, model.ErrorReply{
				Message: "Internal server error",
				Code:    http.StatusInternalServerError,
			})
			return
		}

		c.Set("sessionClaims", claims)
		c.Next()
	}
}

func sessionClaims(c *gin.Context) auth.Claims {
	value, _ := c.Get("sessionClaims")
	claims, _ := value.(auth.Claims)
	return claims
}
