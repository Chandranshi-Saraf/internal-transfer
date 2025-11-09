package handlers

import (
	"net/http"

	"internal-transfers/application"
	"internal-transfers/domain"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService *application.TransactionService
}

func NewTransactionHandler(transactionService *application.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req application.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.transactionService.ProcessTransaction(req); err != nil {
		statusCode := http.StatusInternalServerError
		switch err {
		case domain.ErrAccountNotFound:
			statusCode = http.StatusNotFound
		case domain.ErrInsufficientBalance, domain.ErrInvalidAmount, domain.ErrInvalidAccountID, domain.ErrSameAccountTransfer, domain.ErrInvalidMoney:
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}
