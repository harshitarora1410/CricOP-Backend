package dbHelper

import (
	"backend/database"
	"backend/models"

	"github.com/google/uuid"
)

func TeamExists(teamId string) (bool, error) {

	query := `
	SELECT EXISTS(
		SELECT 1
		FROM teams
		WHERE team_id = $1
		AND archived_at IS NULL
	)
	`

	var exists bool
	err := database.DB.Get(&exists, query, teamId)

	return exists, err
}

func PlayerExists(playerId string) (bool, error) {
	query := `
	SELECT EXISTS(
	SELECT 1
	FROM users
	WHERE id = $1
	)`

	var exists bool
	err := database.DB.Get(&exists, query, playerId)

	return exists, err
}

func AddPlayerToTeam(teamId string, playerID string) error {
	query := `
INSERT INTO team_players(id, team_id, player_id)
VALUES ($1, $2, $3)
on conflict (team_id, player_id) do nothing`

	_, err := database.DB.Exec(query, uuid.New(), teamId, playerID)

	return err
}

func CreateTeam(
	req models.CreateTeamRequest,
	hostUserID string,
) error {

	query := `
	INSERT INTO teams (
		team_id,
	    name,
	    created_by
	)
	VALUES (
		$1, $2, $3
	)
	`

	_, err := database.DB.Exec(query, uuid.New(), req.Name, hostUserID)

	return err
}

func GetTeamPlayers(teamID string) ([]models.UserResponse, error) {

	query := `
	SELECT 
		u.id,
		u.name,
		u.phone_no
	FROM team_players tp
	INNER JOIN users u
	ON tp.player_id = u.id
	WHERE tp.team_id = $1
	`

	players := []models.UserResponse{}
	err := database.DB.Select(&players, query, teamID)

	return players, err
}
func GetTeam(teamID string) (*models.Team, error) {
	var team models.Team

	query := `
		SELECT team_id, name, created_by, created_at, updated_at
		FROM teams
		WHERE team_id = $1
	`

	err := database.DB.Get(&team, query, teamID)
	if err != nil {
		return nil, err
	}

	return &team, nil
}

func GetTeams() ([]models.Team, error) {

	query := `
	SELECT
		team_id,
		name,
		created_at
	FROM teams
	WHERE archived_at IS NULL
	ORDER BY created_at DESC
	`

	teams := []models.Team{}
	err := database.DB.Select(&teams, query)

	return teams, err
}
