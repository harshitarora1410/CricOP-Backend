package handler

import (
	"backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetMatchScorecard(c *gin.Context) {

	matchID := c.Param("matchId")

	scorecard, err := services.GetMatchScorecard(
		matchID,
	)

	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		scorecard,
	)
}
