package handler

import (
	"backend/database/dbHelper"
	"fmt"
	"net/http"

	"backend/models"
	"backend/services"

	"github.com/gin-gonic/gin"
)

func CreateMatch(c *gin.Context) {

	var req models.CreateMatchRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	hostUserID := userID.(string)

	matchID, err := services.CreateMatch(
		req,
		hostUserID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "match created successfully",
		"id":      matchID,
	})
}

func StartMatchToss(c *gin.Context) {
	matchID := c.Param("matchId")

	var req models.Toss
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	err = services.StartMatchToss(
		matchID,
		req,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "toss completed successfully",
	})
}

func StartMatch(c *gin.Context) {
	var req models.StartMatchRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	hostUserID := userID.(string)
	matchID, err := services.StartMatch(
		req,
		hostUserID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "match started successfully",
		"match_id": matchID,
	})
}

func SuperSetupMatchHandler(c *gin.Context) {

	var req models.SuperStartMatchRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		fmt.Println("BIND ERROR:", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	userID, exists := c.Get("user_id")

	if !exists {

		fmt.Println("USER ID MISSING")

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})

		return
	}

	hostUserID := userID.(string)

	matchID, err := services.SuperSetupMatch(
		req,
		hostUserID,
	)

	if err != nil {

		fmt.Println("SUPER SETUP ERROR:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "match created successfully",
		"match_id": matchID,
	})
}

func GetMatches(c *gin.Context) {

	matches, err := services.GetMatches()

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
		matches,
	)
}

func GetMatchByID(c *gin.Context) {

	matchID := c.Param("matchId")

	match, err := services.GetMatchByID(matchID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, match)
}

func UpdateMatchState(c *gin.Context) {
	matchID := c.Param("matchId")

	var req struct {
		StrikerID       *string `json:"striker_id"`
		NonStrikerID    *string `json:"non_striker_id"`
		CurrentBowlerID *string `json:"current_bowler_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := services.UpdateMatchState(matchID, req.StrikerID, req.NonStrikerID, req.CurrentBowlerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Match state updated successfully"})
}

func GetMatchPlayers(c *gin.Context) {
	matchID := c.Param("matchId")

	players, err := dbHelper.GetMatchPlayers(matchID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, players)
}
