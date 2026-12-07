package handler

import (
	"net/http"
	"strconv"

	"github.com/echo-app/echo/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Notifications struct {
	service domain.NotificationService
}

func NewNotifications(service domain.NotificationService) *Notifications {
	return &Notifications{service: service}
}

func (n *Notifications) Register(rg *gin.RouterGroup) {
	rg.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	rg.GET("", n.list)
	rg.GET("/unread-count", n.unreadCount)
	rg.POST("/read", n.markRead)
	rg.POST("/read-all", n.markAllRead)
}

func notificationRecipient(c *gin.Context) (uuid.UUID, bool) {
	value, _ := c.Get("userID")
	recipientID, ok := value.(uuid.UUID)
	if !ok {
		writeDomainError(c, domain.ErrUnauthorized)
	}
	return recipientID, ok
}

// @Summary List notifications
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (default 20)"
// @Param cursor query string false "Cursor from previous page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Router /notifications [get]
func (n *Notifications) list(c *gin.Context) {
	recipientID, ok := notificationRecipient(c)
	if !ok {
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		writeDomainError(c, domain.ErrInvalidInput)
		return
	}

	items, cursor, err := n.service.List(c.Request.Context(), recipientID, limit, c.Query("cursor"))
	if err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications": items, "nextCursor": cursor})
}

// @Summary Count unread notifications
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]int64
// @Failure 401 {object} errorResponse
// @Router /notifications/unread-count [get]
func (n *Notifications) unreadCount(c *gin.Context) {
	recipientID, ok := notificationRecipient(c)
	if !ok {
		return
	}
	count, err := n.service.UnreadCount(c.Request.Context(), recipientID)
	if err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unreadCount": count})
}

// @Summary Mark notification as read
// @Tags notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object true "{\"id\": \"<notification uuid>\"}"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Router /notifications/read [post]
func (n *Notifications) markRead(c *gin.Context) {
	recipientID, ok := notificationRecipient(c)
	if !ok {
		return
	}
	var req struct {
		ID string `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, err)
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		writeDomainError(c, domain.ErrInvalidInput)
		return
	}
	if err := n.service.MarkRead(c.Request.Context(), recipientID, id); err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// @Summary Mark all notifications as read
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]bool
// @Failure 401 {object} errorResponse
// @Router /notifications/read-all [post]
func (n *Notifications) markAllRead(c *gin.Context) {
	recipientID, ok := notificationRecipient(c)
	if !ok {
		return
	}
	if err := n.service.MarkAllRead(c.Request.Context(), recipientID); err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
