package dbHelper

import (
	"context"

	"backend/database"
	"backend/models"

	"github.com/google/uuid"
)

func CreateMatch(
	req models.CreateMatchRequest,
	hostUserID string,
) (string, error) {

	query := `
	INSERT INTO matches (
		id,
		host_user_id,
		team1_id,
		team2_id,
		venue,
		overs,
		players_per_team
	)
	VALUES (
		$1,$2,$3,$4,$5,$6,$7
	)
	`

	_, err := database.DB.Exec(
		context.Background(),
		query,
		uuid.New(),
		hostUserID,
		req.Team1ID,
		req.Team2ID,
		req.Venue,
		req.Overs,
		req.Players_per_team,
	)
	return "", err
}

func StartMatchToss(
	matchID string,
	tossWinnerID string,
	tossDecision string,
) error {

	query := `
	UPDATE matches
	SET
		toss_winner_id = $1,
		toss_decision = $2,
		status = 'live',
		started_at = NOW()
	WHERE id = $3
	`

	_, err := database.DB.Exec(
		context.Background(),
		query,
		tossWinnerID,
		tossDecision,
		matchID,
	)

	return err
}

func StartMatch(
	req models.StartMatchRequest,
	hostUserID string,
) (string, error) {

	matchID := uuid.New()

	query := `
	INSERT INTO matches (
		id,
		host_user_id,
		team1_id,
		team2_id,
		venue,
		overs,
		toss_winner_id,
		toss_decision,
		batting_team_id,
		bowling_team_id,
		striker_id,
		non_striker_id,
		current_bowler_id,
		status,
		started_at
	)
	VALUES (
		$1,$2,$3,$4,$5,$6,
		$7,$8,$9,$10,$11,$12,$13,
		'live',
		NOW()
	)
	`

	tx, err := database.DB.Begin(context.Background())
	if err != nil {
		return "", err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(
		context.Background(),
		query,
		matchID,
		hostUserID,
		req.Team1ID,
		req.Team2ID,
		req.Venue,
		req.Overs,
		req.TossWinnerID,
		req.TossDecision,
		req.BattingTeamID,
		req.BowlingTeamID,
		req.StrikerID,
		req.NonStrikerID,
		req.CurrentBowlerID,
	)

	if err != nil {
		return "", err
	}

	inningID := uuid.New().String()
	inningQuery := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id)
		VALUES ($1, $2, 1, $3, $4)
	`
	_, err = tx.Exec(context.Background(), inningQuery, inningID, matchID, req.BattingTeamID, req.BowlingTeamID)
	if err != nil {
		return "", err
	}

	liveStatsQuery := `
		INSERT INTO live_match_stats (
			match_id, innings_id, batting_team_id, bowling_team_id, 
			striker_id, non_striker_id, bowler_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(context.Background(), liveStatsQuery,
		matchID, inningID, req.BattingTeamID, req.BowlingTeamID,
		req.StrikerID, req.NonStrikerID, req.CurrentBowlerID,
	)
	if err != nil {
		return "", err
	}

	// Initialize player_match_stats for at least the active players
	activePlayers := []string{req.StrikerID, req.NonStrikerID, req.CurrentBowlerID}
	for _, pID := range activePlayers {
		_, err = tx.Exec(context.Background(),
			`INSERT INTO player_match_stats (match_id, player_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			matchID, pID,
		)
		if err != nil {
			return "", err
		}
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return "", err
	}

	return matchID.String(), nil
}

func SuperSetupMatch(
	req models.SuperStartMatchRequest,
	hostUserID string,
) (string, error) {
	tx, err := database.DB.Begin(context.Background())
	if err != nil {
		return "", err
	}
	defer tx.Rollback(context.Background())

	matchID := uuid.New()

	matchQuery := `
	INSERT INTO matches (
		id, host_user_id, team1_id, team2_id, venue, overs,
		toss_winner_id, toss_decision, batting_team_id, bowling_team_id,
		striker_id, non_striker_id, current_bowler_id, status, started_at
	)
	VALUES (
		$1,$2,$3,$4,$5,$6,
		$7,$8,$9,$10,$11,$12,$13,
		'live', NOW()
	)
	`
	_, err = tx.Exec(context.Background(), matchQuery,
		matchID, hostUserID, req.Team1ID, req.Team2ID, req.Venue, req.Overs,
		req.TossWinnerID, req.TossDecision, req.BattingTeamID, req.BowlingTeamID,
		req.StrikerID, req.NonStrikerID, req.CurrentBowlerID,
	)
	if err != nil {
		return "", err
	}

	for _, playerID := range req.Team1Players {
		_, err = tx.Exec(
			context.Background(),
			`
		INSERT INTO player_match_stats (
			match_id,
			player_id
		)
		VALUES ($1, $2)
		ON CONFLICT (player_id, match_id) DO NOTHING
		`,
			matchID,
			playerID,
		)
		if err != nil {
			return "", err
		}
	}

	for _, playerID := range req.Team2Players {
		_, err = tx.Exec(
			context.Background(),
			`
		INSERT INTO player_match_stats (
			match_id,
			player_id
		)
		VALUES ($1, $2)
		ON CONFLICT (player_id, match_id) DO NOTHING
		`,
			matchID,
			playerID,
		)
		if err != nil {
			return "", err
		}
	}

	inningID := uuid.New().String()
	inningQuery := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id)
		VALUES ($1, $2, 1, $3, $4)
	`
	_, err = tx.Exec(context.Background(), inningQuery, inningID, matchID, req.BattingTeamID, req.BowlingTeamID)
	if err != nil {
		return "", err
	}

	// Initialize live_match_stats
	liveStatsQuery := `
		INSERT INTO live_match_stats (
			match_id, innings_id, batting_team_id, bowling_team_id, 
			striker_id, non_striker_id, bowler_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(context.Background(), liveStatsQuery,
		matchID, inningID, req.BattingTeamID, req.BowlingTeamID,
		req.StrikerID, req.NonStrikerID, req.CurrentBowlerID,
	)
	if err != nil {
		return "", err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return "", err
	}
	return matchID.String(), nil
}

func GetLiveMatchState(ctx context.Context, matchID string) (*models.LiveMatchStateResponse, error) {
	query := `
		SELECT 
			m.id::text AS match_id,
			COALESCE(i.id::text, '') AS inning_id,
			COALESCE(m.venue, '') AS venue,
			m.overs,
			m.status::text,
			t1.name AS batting_team_name,
			t2.name AS bowling_team_name,
			COALESCE(u1.name, 'Yet to Bat') AS striker_name,
			COALESCE(u2.name, 'Yet to Bat') AS non_striker_name,
			COALESCE(u3.name, 'Yet to Bowl') AS current_bowler_name,
			COALESCE(i.inning_number, 1) AS inning_number,
			COALESCE(i.total_runs, 0) AS total_runs,
			COALESCE(i.wickets, 0) AS wickets,
			COALESCE(i.completed_overs, 0) AS completed_overs,
			COALESCE(i.balls_in_current_over, 0) AS balls_in_current_over,
			COALESCE(i.overs, 0.0) AS display_overs,
			COALESCE(m.host_user_id::text, '') AS host_user_id
		FROM matches m
		LEFT JOIN teams t1 ON m.batting_team_id = t1.team_id
		LEFT JOIN teams t2 ON m.bowling_team_id = t2.team_id
		LEFT JOIN users u1 ON m.striker_id = u1.id
		LEFT JOIN users u2 ON m.non_striker_id = u2.id
		LEFT JOIN users u3 ON m.current_bowler_id = u3.id
		LEFT JOIN innings i ON m.id = i.match_id AND i.inning_number = (
			SELECT MAX(inning_number) FROM innings WHERE match_id = m.id
		)
		WHERE m.id = $1
	`

	var resp models.LiveMatchStateResponse
	err := database.DB.QueryRow(ctx, query, matchID).Scan( // fix heading
		&resp.MatchID,
		&resp.InningID,
		&resp.Venue,
		&resp.Overs,
		&resp.Status,
		&resp.BattingTeamName,
		&resp.BowlingTeamName,
		&resp.StrikerName,
		&resp.NonStrikerName,
		&resp.CurrentBowlerName,
		&resp.InningNumber,
		&resp.TotalRuns,
		&resp.Wickets,
		&resp.CompletedOvers,
		&resp.BallsInCurrentOver,
		&resp.DisplayOvers,
		&resp.HostUserID,
	)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func GetMatches() ([]models.MatchListResponse, error) {

	query := `
	SELECT
		m.id::text AS match_id,
		m.status::text,
		COALESCE(m.team1_id::text, ''),
		COALESCE(m.team2_id::text, ''),
		COALESCE(m.host_user_id::text, ''),
		COALESCE(t1.name, ''),
		COALESCE(t2.name, ''),
		COALESCE(m.venue, ''),
		COALESCE(m.overs, 0),
		COALESCE(i.inning_number, 1),
		COALESCE(i.total_runs, 0),
		COALESCE(i.wickets, 0),
		COALESCE(i.batting_team_id::text, ''),
		COALESCE(bt.name, '')
	FROM matches m
	JOIN teams t1
		ON m.team1_id = t1.team_id
	JOIN teams t2
		ON m.team2_id = t2.team_id
	LEFT JOIN innings i
		ON i.match_id = m.id AND i.inning_number = (
			SELECT MAX(inning_number) FROM innings WHERE match_id = m.id
		)
	LEFT JOIN teams bt
		ON bt.team_id = i.batting_team_id
	ORDER BY m.created_at DESC
	`

	rows, err := database.DB.Query(
		context.Background(),
		query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []models.MatchListResponse{}

	for rows.Next() {
		var match models.MatchListResponse

		err := rows.Scan(
			&match.ID,
			&match.Status,
			&match.Team1ID,
			&match.Team2ID,
			&match.HostUserID,
			&match.Team1Name,
			&match.Team2Name,
			&match.Venue,
			&match.Overs,
			&match.CurrentInnings,
			&match.TotalRuns,
			&match.Wickets,
			&match.BattingTeamID,
			&match.BattingTeamName,
		)
		if err != nil {
			return nil, err
		}

		matches = append(matches, match)
	}

	return matches, nil
}

func GetMatchByID(
	matchID string,
) (models.MatchDetailsResponse, error) {

	query := `
	SELECT
		m.id::text,
		m.status::text,
		COALESCE(m.venue, ''),
		COALESCE(m.overs, 0),
		t1.team_id::text,
		t1.name,
		t2.team_id::text,
		t2.name,

		COALESCE(m.toss_winner_id::text, ''),
		COALESCE(m.toss_decision::text, ''),
		COALESCE(m.host_user_id::text, '')

	FROM matches m

	JOIN teams t1
		ON t1.team_id = m.team1_id

	JOIN teams t2
		ON t2.team_id = m.team2_id

	WHERE m.id = $1
	`

	var match models.MatchDetailsResponse
	err := database.DB.QueryRow(
		context.Background(),
		query,
		matchID,
	).Scan(
		&match.ID,
		&match.Status,
		&match.Venue,
		&match.Overs,
		&match.Team1ID,
		&match.Team1Name,
		&match.Team2ID,
		&match.Team2Name,
		&match.TossWinnerID,
		&match.TossDecision,
		&match.HostUserID,
	)

	if err != nil {
		return models.MatchDetailsResponse{}, err
	}
	return match, nil
}
