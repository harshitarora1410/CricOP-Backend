package models

type DashboardStats struct {
	LiveMatches      int `json:"liveMatches"`
	TotalMatches     int `json:"totalMatches"`
	TotalPlayers     int `json:"totalPlayers"`
	TotalTeams       int `json:"totalTeams"`
	UpcomingMatches  int `json:"upcomingMatches"`
	CompletedMatches int `json:"completedMatches"`
}
