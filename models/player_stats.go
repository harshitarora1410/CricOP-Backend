package models

type PlayerMatchStatsResponse struct {
	PlayerID     string  `json:"player_id" db:"player_id" binding:"required"`
	MatchID      string  `json:"match_id" db:"match_id" binding:"required"`
	Runs         int     `json:"runs" db:"runs"`
	BallsFaced   int     `json:"balls_faced" db:"balls_faced"`
	Fours        int     `json:"fours" db:"fours"`
	Sixes        int     `json:"sixes" db:"sixes"`
	Wickets      int     `json:"wickets" db:"wickets"`
	OversBowled  float64 `json:"overs_bowled" db:"overs_bowled"`
	RunsConceded int     `json:"runs_conceded" db:"runs_conceded"`
	Catches      int     `json:"catches" db:"catches"`
	RunOuts      int     `json:"run_outs" db:"run_outs"`
}

type PlayerCareerStatsResponse struct {
	PlayerID    string  `json:"player_id" db:"player_id" binding:"required"`
	Matches     int     `json:"matches" db:"matches"`
	Runs        int     `json:"runs" db:"runs"`
	BallsFaced  int     `json:"balls_faced" db:"balls_faced"`
	Fours       int     `json:"fours" db:"fours"`
	Sixes       int     `json:"sixes" db:"sixes"`
	Wickets     int     `json:"wickets" db:"wickets"`
	Catches     int     `json:"catches" db:"catches"`
	OversBowled float64 `json:"overs_bowled" db:"overs_bowled"`
	BattingAvg  float64 `json:"batting_avg" db:"batting_avg"`
	StrikeRate  float64 `json:"strike_rate" db:"strike_rate"`
}
