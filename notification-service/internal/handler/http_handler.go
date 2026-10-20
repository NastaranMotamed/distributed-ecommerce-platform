package handler

import (
	"net/http"
	"shared/health"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"notification-service/internal/dto"
	"notification-service/internal/service"
)

type NotificationHandler struct {
	HealthChecks []health.Check
	service      *service.NotificationService
	logger       *logrus.Entry
}

func NewNotificationHandler(service *service.NotificationService, logger *logrus.Logger) *NotificationHandler {
	return &NotificationHandler{
		service: service,
		logger:  logger.WithField("component", "notification_handler"),
	}
}

func (h *NotificationHandler) Health(c *gin.Context) {
	health.Handler(h.HealthChecks...)(c.Writer, c.Request)
}

func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	if c.GetInt64("userID") <= 0 {
		c.JSON(401, dto.APIResponse{Error: "authentication required"})
		return
	}
	var request dto.CreateNotificationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.WithError(err).Warn("invalid create notification request")
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid request payload"})
		return
	}

	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(int64); ok && id > 0 {
			request.UserID = id
		}
	}

	notification, err := h.service.CreateNotification(c.Request.Context(), request)
	if err != nil {
		h.logger.WithError(err).Error("failed to create notification")
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "notification created", Data: notification})
}

func (h *NotificationHandler) GetNotificationByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid notification id"})
		return
	}

	notification, err := h.service.GetNotificationByID(c.Request.Context(), id)
	if err != nil {
		h.logger.WithError(err).Error("failed to lookup notification by id")
		c.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Error: "notification not found"})
		return
	}

	if c.GetInt64("userID") <= 0 {
		c.JSON(401, dto.APIResponse{Error: "authentication required"})
		return
	}
	if notification.UserID != c.GetInt64("userID") {
		c.JSON(403, dto.APIResponse{Error: "notification access denied"})
		return
	}
	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "notification retrieved", Data: notification})
}

func (h *NotificationHandler) ListNotificationsByUserID(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid user id"})
		return
	}

	if c.GetInt64("userID") <= 0 {
		c.JSON(401, dto.APIResponse{Error: "authentication required"})
		return
	}
	if tokenUserID, exists := c.Get("userID"); exists {
		if id, ok := tokenUserID.(int64); ok && id != userID {
			c.JSON(http.StatusForbidden, dto.APIResponse{Success: false, Error: "unauthorized"})
			return
		}
	}

	notifications, err := h.service.ListNotificationsByUserID(c.Request.Context(), userID)
	if err != nil {
		h.logger.WithError(err).Error("failed to list notifications by user id")
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "notifications retrieved", Data: notifications})
}
