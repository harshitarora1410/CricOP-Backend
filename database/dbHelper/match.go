package dbHelper

import (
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

	matchID := uuid.New()

	_, err := database.DB.Exec(
		query,
		matchID,
		hostUserID,
		req.Team1ID,
		req.Team2ID,
		req.Venue,
		req.Overs,
		req.Players_per_team,
	)
	return matchID.String(), err
}

func StartMatchToss(
	matchID string,
	tossWinnerID string,
	tossDecision string,
) error {
	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var team1ID, team2ID string
	err = tx.Get(&team1ID, `SELECT team1_id::text FROM matches WHERE id = $1`, matchID)
	if err != nil {
		return err
	}
	err = tx.Get(&team2ID, `SELECT team2_id::text FROM matches WHERE id = $1`, matchID)
	if err != nil {
		return err
	}

	battingTeamID := team1ID
	bowlingTeamID := team2ID

	if (tossWinnerID == team1ID && tossDecision == "bowl") || (tossWinnerID == team2ID && tossDecision == "bat") {
		battingTeamID = team2ID
		bowlingTeamID = team1ID
	}

	query := `
	UPDATE matches
	SET
		toss_winner_id = $1,
		toss_decision = $2,
		batting_team_id = $3,
		bowling_team_id = $4,
		status = 'live',
		started_at = NOW(),
		current_inning = 1
	WHERE id = $5
	`

	_, err = tx.Exec(query, tossWinnerID, tossDecision, battingTeamID, bowlingTeamID, matchID)
	if err != nil {
		return err
	}

	inningID := uuid.New().String()
	inningQuery := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id)
		VALUES ($1, $2, 1, $3, $4)
	`
	_, err = tx.Exec(inningQuery, inningID, matchID, battingTeamID, bowlingTeamID)
	if err != nil {
		return err
	}

	liveStatsQuery := `
		INSERT INTO live_match_stats (
			match_id, innings_id, batting_team_id, bowling_team_id
		)
		VALUES ($1, $2, $3, $4)
	`
	_, err = tx.Exec(liveStatsQuery, matchID, inningID, battingTeamID, bowlingTeamID)
	if err != nil {
		return err
	}

	// Automatically populate match_players from team players for basic start flow
	populatePlayersQuery := `
		INSERT INTO match_players (match_id, player_id, team_id)
		SELECT $1, player_id, team_id
		FROM team_players
		WHERE team_id IN ($2, $3)
		ON CONFLICT (match_id, player_id) DO NOTHING
	`
	_, err = tx.Exec(populatePlayersQuery, matchID, team1ID, team2ID)
	if err != nil {
		return err
	}

	// Also initialize player_match_stats for these players
	_, err = tx.Exec(`
		INSERT INTO player_match_stats (match_id, player_id)
		SELECT $1, player_id
		FROM team_players
		WHERE team_id IN ($2, $3)
		ON CONFLICT (match_id, player_id) DO NOTHING
	`, matchID, team1ID, team2ID)
	if err != nil {
		return err
	}

	return tx.Commit()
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

	tx, err := database.DB.Beginx()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var strikerID, nonStrikerID, currentBowlerID interface{}
	strikerID = req.StrikerID
	if req.NonStrikerID != "" {
		nonStrikerID = req.NonStrikerID
	} else {
		nonStrikerID = nil
	}
	currentBowlerID = req.CurrentBowlerID

	_, err = tx.Exec(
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
		strikerID,
		nonStrikerID,
		currentBowlerID,
	)

	if err != nil {
		return "", err
	}

	inningID := uuid.New().String()
	inningQuery := `
		INSERT INTO innings (id, match_id, inning_number, batting_team_id, bowling_team_id)
		VALUES ($1, $2, 1, $3, $4)
	`
	_, err = tx.Exec(inningQuery, inningID, matchID, req.BattingTeamID, req.BowlingTeamID)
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
	_, err = tx.Exec(liveStatsQuery,
		matchID, inningID, req.BattingTeamID, req.BowlingTeamID,
		strikerID, nonStrikerID, currentBowlerID,
	)
	if err != nil {
		return "", err
	}

	activePlayers := []struct {
		ID     string
		TeamID string
	}{
		{req.StrikerID, req.BattingTeamID},
		{req.NonStrikerID, req.BattingTeamID},
		{req.CurrentBowlerID, req.BowlingTeamID},
	}

	for _, p := range activePlayers {
		if p.ID == "" {
			continue
		}
		_, err = tx.Exec(
			`INSERT INTO match_players (match_id, player_id, team_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			matchID, p.ID, p.TeamID,
		)
		if err != nil {
			return "", err
		}
		_, err = tx.Exec(
			`INSERT INTO player_match_stats (match_id, player_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			matchID, p.ID,
		)
		if err != nil {
			return "", err
		}
	}

	err = tx.Commit()
	if err != nil {
		return "", err
	}

	return matchID.String(), nil
}

func SuperSetupMatch(
	req models.SuperStartMatchRequest,
	hostUserID string,
) (string, error) {
	tx, err := database.DB.Beginx()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	matchID := uuid.New()

	var strikerID, nonStrikerID, currentBowlerID interface{}
	strikerID = req.StrikerID
	if req.NonStrikerID != "" {
		nonStrikerID = req.NonStrikerID
	} else {
		nonStrikerID = nil
	}
	currentBowlerID = req.CurrentBowlerID

	matchQuery := `
	INSERT INTO matches (
		id, host_user_id, team1_id, team2_id, venue, overs,
		toss_winner_id, toss_decision, 
		batting_team_id, bowling_team_id,
		striker_id, non_striker_id, current_bowler_id,
		status, started_at
	)
	VALUES (
		$1,$2,$3,$4,$5,$6,
		$7,$8,$9,$10,$11,$12,$13,
		'live', NOW()
	)
	`
	_, err = tx.Exec(matchQuery,
		matchID, hostUserID, req.Team1ID, req.Team2ID, req.Venue, req.Overs,
		req.TossWinnerID, req.TossDecision,
		req.BattingTeamID, req.BowlingTeamID,
		strikerID, nonStrikerID, currentBowlerID,
	)
	if err != nil {
		return "", err
	}

	for _, playerID := range req.Team1Players {
		if playerID == "" {
			continue
		}
		_, err = tx.Exec(
			`
		INSERT INTO match_players (
			match_id,
			player_id,
			team_id
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (player_id, match_id) DO NOTHING
		`,
			matchID,
			playerID,
			req.Team1ID,
		)
		if err != nil {
			return "", err
		}
		_, err = tx.Exec(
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
		if playerID == "" {
			continue
		}
		_, err = tx.Exec(
			`
		INSERT INTO match_players (
			match_id,
			player_id,
			team_id
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (player_id, match_id) DO NOTHING
		`,
			matchID,
			playerID,
			req.Team2ID,
		)
		if err != nil {
			return "", err
		}
		_, err = tx.Exec(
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
	_, err = tx.Exec(inningQuery, inningID, matchID, req.BattingTeamID, req.BowlingTeamID)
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
	_, err = tx.Exec(liveStatsQuery,
		matchID, inningID, req.BattingTeamID, req.BowlingTeamID,
		strikerID, nonStrikerID, currentBowlerID,
	)
	if err != nil {
		return "", err
	}

	err = tx.Commit()
	if err != nil {
		return "", err
	}
	return matchID.String(), nil
}

func GetLiveMatchState(matchID string) (*models.LiveMatchStateResponse, error) {
	query := `
		SELECT 
			m.id::text AS match_id,
			COALESCE(ls.innings_id::text, i.id::text, '') AS inning_id,
			COALESCE(m.team1_id::text, '') AS team1_id,
			COALESCE(m.team2_id::text, '') AS team2_id,
			COALESCE(m.venue, '') AS venue,
			m.overs,
			m.status::text,
			COALESCE(ls.batting_team_id::text, m.batting_team_id::text, '') AS batting_team_id,
			COALESCE(ls.bowling_team_id::text, m.bowling_team_id::text, '') AS bowling_team_id,
			COALESCE(bt.name, tbat.name, '') AS batting_team_name,
			COALESCE(bot.name, tbow.name, '') AS bowling_team_name,
			COALESCE(t1.name, '') AS team_1_name,
			COALESCE(t2.name, '') AS team_2_name,
			COALESCE(ls.striker_id::text, m.striker_id::text, '') AS striker_id,
			COALESCE(ls.non_striker_id::text, m.non_striker_id::text, '') AS non_striker_id,
			COALESCE(ls.bowler_id::text, m.current_bowler_id::text, '') AS current_bowler_id,
			COALESCE(u1.name, mu1.name, 'Yet to Bat') AS striker_name,
			COALESCE(u2.name, mu2.name, 'Yet to Bat') AS non_striker_name,
			COALESCE(u3.name, mu3.name, 'Yet to Bowl') AS current_bowler_name,
			COALESCE(i.inning_number, 1) AS inning_number,
			COALESCE(i.total_runs, 0) AS total_runs,
			COALESCE(i.wickets, 0) AS wickets,
			COALESCE(i.completed_overs, 0) AS completed_overs,
			COALESCE(i.balls_in_current_over, 0) AS balls_in_current_over,
			COALESCE(i.overs, 0.0) AS display_overs,
			COALESCE(m.host_user_id::text, '') AS host_user_id,
			COALESCE(i.target, 0) AS target,
			m.players_per_team
		FROM matches m
		LEFT JOIN live_match_stats ls ON m.id = ls.match_id
		LEFT JOIN teams bt ON ls.batting_team_id = bt.team_id
		LEFT JOIN teams bot ON ls.bowling_team_id = bot.team_id
		LEFT JOIN teams tbat ON m.batting_team_id = tbat.team_id
		LEFT JOIN teams tbow ON m.bowling_team_id = tbow.team_id
		LEFT JOIN teams t1 ON m.team1_id = t1.team_id
		LEFT JOIN teams t2 ON m.team2_id = t2.team_id
		LEFT JOIN users u1 ON ls.striker_id = u1.id
		LEFT JOIN users u2 ON ls.non_striker_id = u2.id
		LEFT JOIN users u3 ON ls.bowler_id = u3.id
		LEFT JOIN users mu1 ON m.striker_id = mu1.id
		LEFT JOIN users mu2 ON m.non_striker_id = mu2.id
		LEFT JOIN users mu3 ON m.current_bowler_id = mu3.id
		LEFT JOIN innings i ON m.id = i.match_id AND i.inning_number = (
			SELECT MAX(inning_number) FROM innings WHERE match_id = m.id
		)
		WHERE m.id = $1
	`

	var resp models.LiveMatchStateResponse
	err := database.DB.Get(&resp, query, matchID)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func GetMatches() ([]models.MatchListResponse, error) {

	query := `
	SELECT
		m.id::text AS id,
		m.status::text,
		COALESCE(m.team1_id::text, '') AS team1_id,
		COALESCE(m.team2_id::text, '') AS team2_id,
		COALESCE(m.host_user_id::text, '') AS host_user_id,
		COALESCE(t1.name, '') AS team_1_name,
		COALESCE(t2.name, '') AS team_2_name,
		COALESCE(m.venue, '') AS venue,
		COALESCE(m.overs, 0) AS overs,
		COALESCE(i.inning_number, 1) AS current_innings,
		COALESCE(i.total_runs, 0) AS total_runs,
		COALESCE(i.wickets, 0) AS wickets,
		COALESCE(i.batting_team_id::text, '') AS batting_team_id,
		COALESCE(bt.name, '') AS batting_team_name,
		m.winner_team_id::text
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

	matches := []models.MatchListResponse{}
	err := database.DB.Select(&matches, query)

	return matches, err
}

func GetMatchByID(
	matchID string,
) (models.MatchDetailsResponse, error) {

	query := `
	SELECT
		m.id::text AS match_id,
		m.status::text,
		COALESCE(m.venue, '') AS venue,
		COALESCE(m.overs, 0) AS overs,
		t1.team_id::text AS team1_id,
		t1.name AS team1_name,
		t2.team_id::text AS team2_id,
		t2.name AS team2_name,

		COALESCE(m.toss_winner_id::text, '') AS toss_winner_id,
		COALESCE(m.toss_decision::text, '') AS toss_decision,
		m.winner_team_id::text AS winner_team_id,
		COALESCE(m.host_user_id::text, '') AS host_user_id

	FROM matches m

	JOIN teams t1
		ON t1.team_id = m.team1_id

	JOIN teams t2
		ON t2.team_id = m.team2_id

	WHERE m.id = $1
	`

	var match models.MatchDetailsResponse
	err := database.DB.Get(&match, query, matchID)

	if err != nil {
		return models.MatchDetailsResponse{}, err
	}
	return match, nil
}

func UpdateMatchState(matchID string, strikerID, nonStrikerID, bowlerID *string) error {
	// Sanitize empty strings to nil for UUID columns
	if strikerID != nil && *strikerID == "" {
		strikerID = nil
	}
	if nonStrikerID != nil && *nonStrikerID == "" {
		nonStrikerID = nil
	}
	if bowlerID != nil && *bowlerID == "" {
		bowlerID = nil
	}

	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	matchQuery := `
	UPDATE matches
	SET striker_id = COALESCE($1, striker_id),
	    non_striker_id = COALESCE($2, non_striker_id),
	    current_bowler_id = COALESCE($3, current_bowler_id)
	WHERE id = $4
	`
	_, err = tx.Exec(matchQuery, strikerID, nonStrikerID, bowlerID, matchID)
	if err != nil {
		return err
	}

	liveQuery := `
	UPDATE live_match_stats
	SET striker_id = COALESCE($1, striker_id),
	    non_striker_id = COALESCE($2, non_striker_id),
	    bowler_id = COALESCE($3, bowler_id)
	WHERE match_id = $4
	`
	_, err = tx.Exec(liveQuery, strikerID, nonStrikerID, bowlerID, matchID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func GetMatchPlayers(matchID string) ([]models.UserResponse, error) {
	query := `
	SELECT 
		u.id,
		u.name,
		u.phone_no,
		mp.team_id::text as team_id
	FROM match_players mp
	INNER JOIN users u ON mp.player_id = u.id
	WHERE mp.match_id = $1
	`

	players := []models.UserResponse{}
	err := database.DB.Select(&players, query, matchID)

	return players, err
}
