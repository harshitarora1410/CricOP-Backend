package handler

import (
	"backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetMatchScorecard(c *gin.Context) {

	matchID, err := uuid.Parse(
		c.Param("matchId"),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid match id",
		})
		return
	}

	scorecard, err := services.GetMatchScorecard(
		matchID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, scorecard)
}
