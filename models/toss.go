package models

type Toss struct {
	TossWinnerID string `json:"toss_winner_id" binding:"required"`
	TossDecision string `json:"toss_decision" binding:"required"`
}
