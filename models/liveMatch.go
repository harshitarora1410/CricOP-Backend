package models

type LiveMatchResponse struct {
	ID                 string            `json:"id"`
	Team1ID            string            `json:"team1_id"`
	Team2ID            string            `json:"team2_id"`
	Team1Name          string            `json:"team_1_name"`
	Team2Name          string            `json:"team_2_name"`
	BattingTeamName    string            `json:"batting_team_name"`
	BowlingTeamName    string            `json:"bowling_team_name"`
	CurrentInnings     int               `json:"currentInnings"`
	TotalRuns          int               `json:"total_runs"`
	Wickets            int               `json:"wickets"`
	CompletedOvers     int               `json:"completed_overs"`
	BallsInCurrentOver int               `json:"balls_in_current_over"`
	StrikerID          *string           `json:"striker_id"`
	NonStrikerID       *string           `json:"non_striker_id"`
	CurrentBowlerID    *string           `json:"current_bowler_id"`
	StrikerName        *string           `json:"striker_name"`
	NonStrikerName     *string           `json:"non_striker_name"`
	BowlerName         *string           `json:"bowler_name"`
	Innings            []InningsResponse `json:"innings"`
}

type InningsResponse struct {
	ID           string         `json:"id"`
	InningNumber int            `json:"inning_number"`
	BattingTeam  string         `json:"battingTeam"`
	Runs         int            `json:"runs"`
	Wickets      int            `json:"wickets"`
	Balls        int            `json:"balls"`
	Batsmen      []BatsmanScore `json:"batsmen"`
	Bowlers      []BowlerScore  `json:"bowlers"`
}

type BatsmanScore struct {
	PlayerID string `json:"playerId"`
	Runs     int    `json:"runs"`
	Balls    int    `json:"balls"`
	IsOut    bool   `json:"isOut"`
}

type BowlerScore struct {
	PlayerID string `json:"playerId"`
	Overs    int    `json:"overs"`
	Balls    int    `json:"balls"`
	Maidens  int    `json:"maidens"`
	Runs     int    `json:"runs"`
	Wickets  int    `json:"wickets"`
}
type MatchListResponse struct {
	ID              string `json:"id" db:"id" binding:"required"`
	Status          string `json:"status" db:"status" binding:"required"`
	Team1ID         string `json:"team1_id" db:"team1_id" binding:"required"`
	Team2ID         string `json:"team2_id" db:"team2_id" binding:"required"`
	HostUserID      string `json:"host_user_id" db:"host_user_id" binding:"required"`
	Team1Name       string `json:"team_1_name" db:"team_1_name" binding:"required"`
	Team2Name       string `json:"team_2_name" db:"team_2_name" binding:"required"`
	Venue           string `json:"venue" db:"venue"`
	Overs           int    `json:"overs" db:"overs" binding:"required"`
	CurrentInnings  int    `json:"currentInnings" db:"current_innings"`
	TotalRuns       int    `json:"total_runs" db:"total_runs"`
	Wickets         int    `json:"wickets" db:"wickets"`
	BattingTeamID   string `json:"batting_team_id" db:"batting_team_id"`
	BattingTeamName string `json:"batting_team_name" db:"batting_team_name"`
	WinnerTeamID    *string `json:"winner_team_id" db:"winner_team_id"`
}
