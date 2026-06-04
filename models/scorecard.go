package models

type BattingScorecard struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`

	Runs       int `json:"runs"`
	BallsFaced int `json:"balls_faced"`

	Fours int `json:"fours"`
	Sixes int `json:"sixes"`
}

type BowlingScorecard struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`

	OversBowled  float64 `json:"overs_bowled"`
	RunsConceded int     `json:"runs_conceded"`

	Wickets int `json:"wickets"`
}

type BallScoreRequest struct {
	Runs      int    `json:"runs"`
	StrikerID string `json:"striker_id"`
	BowlerID  string `json:"bowler_id"`
	IsWicket  bool   `json:"is_wicket"`
}

type TeamScorecard struct {
	TeamID   string `json:"team_id"`
	TeamName string `json:"team_name"`

	Batting []BattingScorecard `json:"batting"`
	Bowling []BowlingScorecard `json:"bowling"`
}

type MatchScorecardResponse struct {
	MatchID string `json:"match_id"`

	Batting []BattingScorecard `json:"batting"`
	Bowling []BowlingScorecard `json:"bowling"`
}
