package handler

import (
	"backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetPlayerMatchStats(c *gin.Context) {

	playerID := c.Param("playerId")
	matchID := c.Param("matchId")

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

func GetPlayerCareerStats(c *gin.Context) {

	playerID := c.Param("playerId")

	stats, err := services.GetPlayerCareerStats(
		playerID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}
