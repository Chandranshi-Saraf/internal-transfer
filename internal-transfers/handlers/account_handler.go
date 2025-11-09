package handlers

import (
	"net/http"
	"strconv"

	"internal-transfers/application"
	"internal-transfers/domain"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	accountService *application.AccountService
}

func NewAccountHandler(accountService *application.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req application.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.accountService.CreateAccount(req); err != nil {
		statusCode := http.StatusInternalServerError
		switch err {
		case domain.ErrAccountAlreadyExists:
			statusCode = http.StatusConflict
		case domain.ErrInvalidAccountID, domain.ErrInvalidMoney:
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}

func (h *AccountHandler) GetAccount(c *gin.Context) {
	accountIDStr := c.Param("account_id")
	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}

	account, err := h.accountService.GetAccount(accountID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == domain.ErrAccountNotFound {
			statusCode = http.StatusNotFound
		} else if err == domain.ErrInvalidAccountID {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}
