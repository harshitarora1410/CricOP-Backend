package routes

import (
	"time"

	"backend/handler"
	"backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://192.168.0.176:5173",
			//"http://192.168.1.8:5173",
			"http://localhost:5173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           7 * 24 * time.Hour,
	}))
	auth := r.Group("/auth")
	{
		auth.POST("/signup", handler.Signup)
		auth.POST("/login", handler.Login)
		auth.POST("/reset-password", handler.ResetPassword)
	}

	//users := r.Group("/users")
	//{
	//	users.GET("/players", handler.GetAllUsers)
	//}

	public := r.Group("/users")
	{
		public.GET("/players", handler.GetUsers) // getusers
		public.GET("/teams/:id/players", handler.GetTeamPlayers)
		public.GET("/profile/:username", handler.GetUserByUsername)
		public.GET("/teams", handler.GetTeams)

		//public.GET("/matches/:id/live", handler.GetLiveMatchState)

		// GetMatches / Live Scores endpoints
		// public.GET("/matches", handler.GetLiveMatches)
		// public.GET("/matches/:id", handler.GetMatch)
		public.GET("/matches", handler.GetMatches)
		public.GET("/matches/:matchId", handler.GetMatchByID)
		public.GET("/matches/:matchId/live", handler.GetLiveMatchState)
		public.GET("/matches/:matchId/scorecard", handler.GetMatchScorecard)
		public.GET("/matches/:matchId/players", handler.GetMatchPlayers)
		//public.GET("/matches/:id", handler.GetMatchByID)
		public.GET("/players/:playerId/stats", handler.GetPlayerCareerStats)
		public.GET("/players/:playerId/matches/:matchId/stats", handler.GetPlayerMatchStats)

		// Dashboard Statistics
		public.GET("/statistics/dashboard", handler.GetDashboardStats)
	}

	protected := r.Group("/users")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/me", handler.GetProfile)

		// players routes
		protected.POST("/players", handler.CreatePlayer)

		// matches routes
		protected.POST("/matches", handler.CreateMatch)
		protected.POST("/matches/:matchId/toss", handler.StartMatchToss)
		protected.POST("/matches/start", handler.StartMatch)
		protected.POST("/matches/setup", handler.SuperSetupMatchHandler)
		protected.PATCH("/matches/:matchId/state", handler.UpdateMatchState)

		// innings routes
		protected.POST("/matches/:matchId/innings", handler.StartInning)

		// teams routes
		protected.POST("/teams", handler.CreateTeams)
		//protected.GET("/teams", handler.GetTeam)
		//protected.GET("/teams/:id/players", handler.GetTeamPlayers)
		protected.POST("/teams/:id/player", handler.AddPlayerToTeam)

		// user routes
		//protected.GET("/profile/:username", handler.GetUserByUsername)

		// deliveries
		//protected.POST("/deliveries", handler.CreateDelivery)
		protected.POST("/innings/:inning_id/deliveries", handler.CreateDelivery)
		protected.POST("/matches/:matchId/undo", handler.UndoLastBall)
	}
}
