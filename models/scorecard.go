package models

type BattingScorecard struct {
	PlayerID   string `json:"player_id" db:"player_id"`
	PlayerName string `json:"player_name" db:"player_name"`

	Runs       int `json:"runs" db:"runs"`
	BallsFaced int `json:"balls_faced" db:"balls_faced"`

	Fours int  `json:"fours" db:"fours"`
	Sixes int  `json:"sixes" db:"sixes"`
	IsOut bool `json:"is_out" db:"is_out"`
	DismissalType *string `json:"dismissal_type" db:"dismissal_type"`
}

type BowlingScorecard struct {
	PlayerID   string `json:"player_id" db:"player_id"`
	PlayerName string `json:"player_name" db:"player_name"`

	OversBowled  float64 `json:"overs_bowled" db:"overs_bowled"`
	BallsBowled  int     `json:"balls_bowled" db:"balls_bowled"`
	RunsConceded int     `json:"runs_conceded" db:"runs_conceded"`

	Wickets int `json:"wickets" db:"wickets"`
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
