package dbHelper

import (
	"backend/database"
	"backend/models"
	"context"
)

func GetDashboardStats(ctx context.Context) (models.DashboardStats, error) {
	var stats models.DashboardStats

	// Get Live Matches
	err := database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM matches WHERE status = 'live'").Scan(&stats.LiveMatches)
	if err != nil {
		return stats, err
	}

	// Get Total Matches
	err = database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM matches").Scan(&stats.TotalMatches)
	if err != nil {
		return stats, err
	}

	// Get Total Players
	err = database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&stats.TotalPlayers)
	if err != nil {
		return stats, err
	}

	// Get Total Teams
	err = database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM teams").Scan(&stats.TotalTeams)
	if err != nil {
		return stats, err
	}

	// Get Upcoming Matches (scheduled)
	err = database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM matches WHERE status = 'scheduled'").Scan(&stats.UpcomingMatches)
	if err != nil {
		return stats, err
	}

	// Get Completed Matches
	err = database.DB.QueryRow(ctx, "SELECT COUNT(*) FROM matches WHERE status = 'completed'").Scan(&stats.CompletedMatches)
	if err != nil {
		return stats, err
	}

	return stats, nil
}
