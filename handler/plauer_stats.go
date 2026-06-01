package handler

import (
	"backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetPlayerMatchStats(c *gin.Context) {

	playerID, err := uuid.Parse(
		c.Param("playerId"),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid player id",
		})
		return
	}

	matchID, err := uuid.Parse(
		c.Param("matchId"),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid match id",
		})
		return
	}

	stats, err := services.GetPlayerMatchStats(
		playerID,
		matchID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}
