package dbHelper

import (
	"backend/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

func InsertDelivery(
	tx *sqlx.Tx,
	d models.DeliveryRecord,
) error {
	query := `
INSERT INTO deliveries (
id,
inning_id,
over_number,
ball_number,
striker_id,
non_striker_id,
bowler_id,
runs_bat,
extras,
extra_type,
total_runs,
wicket,
wicket_type,
fielder_id,
player_out_id,
is_free_hit,
is_legal_delivery
)
VALUES (
$1, $2, $3, $4,
$5, $6, $7, $8,
$9, $10, $11, $12,
$13, $14, $15, $16, $17
)
`
	_, err := tx.Exec(
		query,
		uuid.New(),
		d.InningID,
		d.OverNumber,
		d.BallNumber,
		d.StrikerID,
		d.NonStrikerID,
		d.BowlerID,
		d.RunsBat,
		d.Extras,
		d.ExtraType,
		d.TotalRuns,
		d.Wicket,
		d.WicketType,
		d.FielderID,
		d.PlayerOutID,
		d.IsFreeHit,
		d.IsLegalDelivery,
	)
	return err
}

func UpdateInningStats(
	tx *sqlx.Tx,
	inningID string,
	totalRuns int,
	extras int,
	isLegalDelivery bool,
	isWicket bool,
	legalBallsBefore int,
) error {
	nextTotalBalls := legalBallsBefore
	if isLegalDelivery {
		nextTotalBalls++
	}

	completedOvers := nextTotalBalls / 6
	ballsInOver := nextTotalBalls % 6
	oversFloat := float64(completedOvers) + float64(ballsInOver)*0.1

	query := `
	UPDATE innings
	SET total_runs = total_runs + $1,
	    extras = extras + $2,
	    wickets = wickets + $3,
	    completed_overs = $4,
	    balls_in_current_over = $5,
	    overs = $6
	WHERE id = $7
	`

	wicketCount := 0
	if isWicket {
		wicketCount = 1
	}
	_, err := tx.Exec(
		query,
		totalRuns,
		extras,
		wicketCount,
		completedOvers,
		ballsInOver,
		oversFloat,
		inningID,
	)
	return err
}

func UpdateBattingScorecard(tx *sqlx.Tx, inningID string, playerID uuid.UUID, runs int, isLegalDelivery bool, isWicket bool, dismissalType *string) error {
	query := `
		INSERT INTO batting_scorecards (id, inning_id, player_id, runs, balls_faced, fours, sixes, is_out, dismissal_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (inning_id, player_id) DO UPDATE SET
			runs = batting_scorecards.runs + EXCLUDED.runs,
			balls_faced = batting_scorecards.balls_faced + EXCLUDED.balls_faced,
			fours = batting_scorecards.fours + EXCLUDED.fours,
			sixes = batting_scorecards.sixes + EXCLUDED.sixes,
			is_out = EXCLUDED.is_out,
			dismissal_type = EXCLUDED.dismissal_type
	`

	ballsFaced, fours, sixes := 0, 0, 0
	if isLegalDelivery {
		ballsFaced = 1
	}
	if runs == 4 {
		fours = 1
	}
	if runs == 6 {
		sixes = 1
	}

	_, err := tx.Exec(query, uuid.New(), inningID, playerID, runs, ballsFaced, fours, sixes, isWicket, dismissalType)
	return err
}

func UpdateBowlingScorecard(
	tx *sqlx.Tx,
	inningID string,
	bowlerID uuid.UUID,
	totalRuns int,
	isLegalDelivery bool,
	isWicket bool,
	wicketType *string,
) error {

	query := `
INSERT INTO bowling_scorecards (
id,
inning_id,
player_id,
runs_conceded,
balls_bowled,
wickets
)
VALUES ($1, $2, $3, $4, $5, $6)

ON CONFLICT (inning_id, player_id)
DO UPDATE SET
runs_conceded =
bowling_scorecards.runs_conceded +
EXCLUDED.runs_conceded,

balls_bowled =
bowling_scorecards.balls_bowled +
EXCLUDED.balls_bowled,

wickets =
bowling_scorecards.wickets +
EXCLUDED.wickets
`

	wicketCount := 0
	if isWicket &&
		wicketType != nil &&
		*wicketType != "run_out" &&
		*wicketType != "retired_hurt" &&
		*wicketType != "retired_out" &&
		*wicketType != "obstructing_the_field" &&
		*wicketType != "timed_out" {
		wicketCount = 1
	}

	legalBalls := 0
	if isLegalDelivery {
		legalBalls = 1
	}

	_, err := tx.Exec(
		query,
		uuid.New(),
		inningID,
		bowlerID,
		totalRuns,
		legalBalls,
		wicketCount,
	)

	return err
}

func RotateStrike(
	tx *sqlx.Tx,
	inningID string,
) error {

	_, err := tx.Exec(
		`
UPDATE live_match_stats
SET striker_id = non_striker_id,
non_striker_id = striker_id
WHERE innings_id = $1 AND striker_id IS NOT NULL AND non_striker_id IS NOT NULL
`,
		inningID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`
UPDATE matches
SET striker_id = non_striker_id,
    non_striker_id = striker_id
WHERE id = (SELECT match_id FROM innings WHERE id = $1)
AND striker_id IS NOT NULL AND non_striker_id IS NOT NULL
`,
		inningID,
	)

	return err
}

func CheckAndConcludeMatch(tx *sqlx.Tx, inningID string) (bool, error) {
	query := `
		SELECT 
			i.match_id::text AS match_id, i.inning_number, i.total_runs, i.wickets, i.completed_overs, i.balls_in_current_over,
			m.overs AS match_total_overs, m.players_per_team, m.batting_team_id::text AS batting_team_id, m.bowling_team_id::text AS bowling_team_id,
			COALESCE((SELECT total_runs FROM innings WHERE match_id = i.match_id AND inning_number = 1), 0) AS inning1_runs
		FROM innings i
		JOIN matches m ON i.match_id = m.id
		WHERE i.id = $1
	`

	var state struct {
		MatchID            string `db:"match_id"`
		InningNumber       int    `db:"inning_number"`
		TotalRuns          int    `db:"total_runs"`
		Wickets            int    `db:"wickets"`
		CompletedOvers     int    `db:"completed_overs"`
		BallsInCurrentOver int    `db:"balls_in_current_over"`
		MatchTotalOvers    int    `db:"match_total_overs"`
		PlayersPerTeam     int    `db:"players_per_team"`
		BattingTeamID      string `db:"batting_team_id"`
		BowlingTeamID      string `db:"bowling_team_id"`
		Inning1Runs        int    `db:"inning1_runs"`
	}

	err := tx.Get(&state, query, inningID)
	if err != nil {
		return false, err
	}
	if state.InningNumber != 2 {
		return false, nil
	}

	target := state.Inning1Runs + 1

	var squadSize int
	err = tx.Get(&squadSize, `SELECT COUNT(*) FROM match_players WHERE match_id = $1 AND team_id = $2`, state.MatchID, state.BattingTeamID)
	if err != nil {
		squadSize = state.PlayersPerTeam
	}
	maxWickets := state.PlayersPerTeam - 1
	if squadSize > 0 && squadSize-1 < maxWickets {
		maxWickets = squadSize - 1
	}
	isAllOut := state.Wickets >= maxWickets
	isOversFinished := state.CompletedOvers >= state.MatchTotalOvers && state.BallsInCurrentOver == 0

	var winnerTeamID *string
	matchEnded := false

	if state.TotalRuns >= target {
		winnerTeamID = &state.BattingTeamID
		matchEnded = true
	} else if isAllOut || isOversFinished {
		matchEnded = true
		if state.TotalRuns < state.Inning1Runs {
			winnerTeamID = &state.BowlingTeamID
		} else {
			winnerTeamID = nil
		}
	}

	if matchEnded {
		updateQuery := `
			UPDATE matches
			SET status = 'completed',
			    winner_team_id = $1,
			    ended_at = NOW()
			WHERE id = $2
		`
		_, err = tx.Exec(updateQuery, winnerTeamID, state.MatchID)
		if err != nil {
			return false, err
		}
		return true, nil
	}

	return false, nil
}

func UpdateLiveMatchStats(
	tx *sqlx.Tx,
	inningID string,
	runs int,
	isWicket bool,
	isLegalDelivery bool,
) error {
	wicketCount := 0
	if isWicket {
		wicketCount = 1
	}

	legalBallCount := 0
	if isLegalDelivery {
		legalBallCount = 1
	}

	query := `
	UPDATE live_match_stats
	SET current_score = current_score + $1,
	    wickets = wickets + $2,
	    legal_balls = legal_balls + $3,
	    current_over = (legal_balls + $3) / 6,
	    last_updated = NOW()
	WHERE innings_id = $4
	`

	_, err := tx.Exec(query, runs, wicketCount, legalBallCount, inningID)
	return err
}
