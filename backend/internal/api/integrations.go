package api

import (
	"net/http"
	"strconv"

	"arcadia-grants/internal/database"
	"arcadia-grants/internal/services"

	"github.com/gin-gonic/gin"
)

// IntegrationsHandler handles VELES EMPIRE integrations
type IntegrationsHandler struct {
	arcadiaIDService     *services.ArcadiaIDService
	arcadiaPayService    *services.ArcadiaPayService
	velesSecurityService *services.VelesSecurityService
	telegramService      *services.TelegramService
}

// NewIntegrationsHandler creates a new integrations handler
func NewIntegrationsHandler(
	arcadiaIDService *services.ArcadiaIDService,
	arcadiaPayService *services.ArcadiaPayService,
	velesSecurityService *services.VelesSecurityService,
	telegramService *services.TelegramService,
) *IntegrationsHandler {
	return &IntegrationsHandler{
		arcadiaIDService:     arcadiaIDService,
		arcadiaPayService:    arcadiaPayService,
		velesSecurityService: velesSecurityService,
		telegramService:      telegramService,
	}
}

// Arcadia ID endpoints

// VerifyIdentityHandler handles identity verification
func (h *IntegrationsHandler) VerifyIdentityHandler(c *gin.Context) {
	var request struct {
		WalletAddress string `json:"wallet_address" binding:"required"`
		Signature     string `json:"signature" binding:"required"`
		Message       string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	verification, err := h.arcadiaIDService.VerifyIdentity(c.Request.Context(), request.WalletAddress, request.Signature, request.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"verification": verification})
}

// GetIdentityInfoHandler handles identity info retrieval
func (h *IntegrationsHandler) GetIdentityInfoHandler(c *gin.Context) {
	walletAddress := c.Param("address")
	if walletAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Wallet address is required"})
		return
	}

	info, err := h.arcadiaIDService.GetIdentityInfo(c.Request.Context(), walletAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"identity": info})
}

// Arcadia Pay endpoints

// CreatePaymentHandler handles payment creation
func (h *IntegrationsHandler) CreatePaymentHandler(c *gin.Context) {
	var payment services.PaymentRequest
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.arcadiaPayService.CreatePayment(c.Request.Context(), &payment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"payment": response})
}

// GetPaymentStatusHandler handles payment status retrieval
func (h *IntegrationsHandler) GetPaymentStatusHandler(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment ID is required"})
		return
	}

	status, err := h.arcadiaPayService.GetPaymentStatus(c.Request.Context(), paymentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": status})
}

// GetBalanceHandler handles balance retrieval
func (h *IntegrationsHandler) GetBalanceHandler(c *gin.Context) {
	walletAddress := c.Param("address")
	if walletAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Wallet address is required"})
		return
	}

	balance, err := h.arcadiaPayService.GetBalance(c.Request.Context(), walletAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"balance": balance})
}

// VELES Security endpoints

// ScanTransactionHandler handles transaction scanning
func (h *IntegrationsHandler) ScanTransactionHandler(c *gin.Context) {
	txHash := c.Param("hash")
	if txHash == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Transaction hash is required"})
		return
	}

	scan, err := h.velesSecurityService.ScanTransaction(c.Request.Context(), txHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"scan": scan})
}

// ValidateAddressHandler handles address validation
func (h *IntegrationsHandler) ValidateAddressHandler(c *gin.Context) {
	address := c.Param("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Address is required"})
		return
	}

	validation, err := h.velesSecurityService.ValidateAddress(c.Request.Context(), address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"validation": validation})
}

// Telegram endpoints

// SendNotificationHandler handles notification sending
func (h *IntegrationsHandler) SendNotificationHandler(c *gin.Context) {
	var request struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.telegramService.SendNotification(c.Request.Context(), request.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification sent successfully"})
}

// SendGrantNotificationHandler handles grant notification sending
func (h *IntegrationsHandler) SendGrantNotificationHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("grantId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	notificationType := c.Query("type")
	if notificationType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Notification type is required"})
		return
	}

	// TODO: Get grant from database
	// For now, create a mock grant
	grant := &database.Grant{
		ID:              uint(grantID),
		Title:           "Sample Grant",
		Applicant:       "0x1234567890abcdef",
		RequestedAmount: "1000",
		GrantType:       "development",
		Status:          "approved",
		ApprovedAmount:  "1000",
	}

	err = h.telegramService.SendGrantNotification(c.Request.Context(), grant, notificationType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Grant notification sent successfully"})
}
