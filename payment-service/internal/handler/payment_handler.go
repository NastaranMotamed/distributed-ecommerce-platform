package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"payment-service/internal/dto"
	"payment-service/internal/service"
)

type PaymentHandler struct {
	service *service.PaymentService
	logger  *logrus.Entry
}

func NewPaymentHandler(service *service.PaymentService, logger *logrus.Logger) *PaymentHandler {
	return &PaymentHandler{
		service: service,
		logger:  logger.WithField("component", "payment_handler"),
	}
}

func (h *PaymentHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "service is healthy"})
}

func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var request dto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.WithError(err).Warn("invalid create payment request")
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid request payload"})
		return
	}

	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(int64); ok && id > 0 {
			request.UserID = id
		}
	}

	payment, err := h.service.CreatePayment(c.Request.Context(), request)
	if err != nil {
		h.logger.WithError(err).Error("failed to create payment")
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "payment created", Data: payment})
}

func (h *PaymentHandler) GetPaymentByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid payment id"})
		return
	}

	payment, err := h.service.GetPaymentByID(c.Request.Context(), id)
	if err != nil {
		h.logger.WithError(err).Error("failed to lookup payment by id")
		c.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Error: "payment not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "payment retrieved", Data: payment})
}

func (h *PaymentHandler) GetPaymentByOrderID(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("orderId"), 10, 64)
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid order id"})
		return
	}

	payment, err := h.service.GetPaymentByOrderID(c.Request.Context(), orderID)
	if err != nil {
		h.logger.WithError(err).Error("failed to lookup payment by order id")
		c.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Error: "payment not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "payment retrieved", Data: payment})
}

func (h *PaymentHandler) Webhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.logger.WithError(err).Error("failed to read webhook request body")
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "invalid webhook payload"})
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: "missing stripe signature header"})
		return
	}

	if err := h.service.HandleStripeWebhook(c.Request.Context(), rawBody, signature); err != nil {
		h.logger.WithError(err).Error("stripe webhook handling failed")
		c.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "webhook processed"})
}
