package dbHelper

import (
	"backend/database"
	"backend/models"
	"context"
)

func GetLiveMatch(
	ctx context.Context,
	matchID string,
) (*models.LiveMatchResponse, error) {

	query := `
SELECT
m.id::text AS id,
m.team1_id::text AS team1_id,
m.team2_id::text AS team2_id,
t1.name AS team_1_name,
t2.name AS team_2_name,
i.inning_number AS currentInnings,
i.total_runs AS total_runs,
i.wickets AS wickets,
i.completed_overs AS completed_overs,
i.balls_in_current_over AS balls_in_current_over,
COALESCE(lms.striker_id::text, '') AS striker_id,
COALESCE(lms.non_striker_id::text, '') AS non_striker_id,
COALESCE(lms.bowler_id::text, '') AS current_bowler_id
FROM matches m

JOIN innings i
ON i.match_id = m.id
    
LEFT JOIN live_match_stats lms
ON lms.innings_id = i.id

JOIN teams t1
ON t1.team_id = m.team1_id

JOIN teams t2
ON t2.team_id = m.team2_id

WHERE m.id = $1
ORDER BY i.inning_number DESC
LIMIT 1
`

	var live models.LiveMatchResponse

	err := database.DB.Get(&live, query, matchID)

	if err != nil {
		return nil, err
	}

	live.BattingTeamName = live.Team1Name
	live.BowlingTeamName = live.Team2Name

	return &live, nil
}
