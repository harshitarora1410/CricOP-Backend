package models

type PlayerMatchStatsResponse struct {
	PlayerID string `json:"player_id"`
	MatchID  string `json:"match_id"`

	Runs       int `json:"runs"`
	BallsFaced int `json:"balls_faced"`

	Fours int `json:"fours"`
	Sixes int `json:"sixes"`

	Wickets int `json:"wickets"`

	OversBowled  float64 `json:"overs_bowled"`
	RunsConceded int     `json:"runs_conceded"`

	Catches int `json:"catches"`
	RunOuts int `json:"run_outs"`
}
