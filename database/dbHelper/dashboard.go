package dbHelper

import (
	"backend/database"
	"backend/models"
	"context"
)

func GetDashboardStats(ctx context.Context) (models.DashboardStats, error) {
	var stats models.DashboardStats

	err := database.DB.Get(&stats.LiveMatches, "SELECT COUNT(*) FROM matches WHERE status = 'live'")
	if err != nil {
		return stats, err
	}

	err = database.DB.Get(&stats.TotalMatches, "SELECT COUNT(*) FROM matches")
	if err != nil {
		return stats, err
	}

	err = database.DB.Get(&stats.TotalPlayers, "SELECT COUNT(*) FROM users")
	if err != nil {
		return stats, err
	}

	err = database.DB.Get(&stats.TotalTeams, "SELECT COUNT(*) FROM teams")
	if err != nil {
		return stats, err
	}

	err = database.DB.Get(&stats.UpcomingMatches, "SELECT COUNT(*) FROM matches WHERE status = 'scheduled'")
	if err != nil {
		return stats, err
	}

	err = database.DB.Get(&stats.CompletedMatches, "SELECT COUNT(*) FROM matches WHERE status = 'completed'")
	if err != nil {
		return stats, err
	}

	return stats, nil
}
