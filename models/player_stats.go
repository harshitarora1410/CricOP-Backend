package models

type PlayerMatchStatsResponse struct {
	PlayerID     string  `json:"player_id" binding:"required"`
	MatchID      string  `json:"match_id" binding:"required"`
	Runs         int     `json:"runs"`
	BallsFaced   int     `json:"balls_faced"`
	Fours        int     `json:"fours"`
	Sixes        int     `json:"sixes"`
	Wickets      int     `json:"wickets"`
	OversBowled  float64 `json:"overs_bowled"`
	RunsConceded int     `json:"runs_conceded"`
	Catches      int     `json:"catches"`
	RunOuts      int     `json:"run_outs" `
}

type PlayerCareerStatsResponse struct {
	PlayerID    string  `json:"player_id" binding:"required"`
	Matches     int     `json:"matches"`
	Runs        int     `json:"runs"`
	BallsFaced  int       `json:"balls_faced"`
	Fours       int       `json:"fours"`
	Sixes       int       `json:"sixes"`
	Wickets     int       `json:"wickets"`
	Catches     int       `json:"catches"`
	OversBowled float64   `json:"overs_bowled"`
	BattingAvg  float64   `json:"batting_avg"`
	StrikeRate  float64   `json:"strike_rate"`
}
