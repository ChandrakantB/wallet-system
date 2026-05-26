package handler

import (
	"net/http"
	"wallet-service/internal/model"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
)

func GetBalance(c *gin.Context) {

	userID := c.MustGet("user_id").(string)

	balance, err := service.GetBalance(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"balance": balance,
	})
}

func Deposit(c *gin.Context) {

	userID := c.MustGet("user_id").(string)

	var req model.DepositRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := service.DepositMoney(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "deposit successful",
	})
}