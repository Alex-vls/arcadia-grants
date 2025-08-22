package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(r *gin.Engine, services *Services) {
	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Health check
		v1.GET("/health", healthCheck)

		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", services.Auth.RegisterUserHandler)
			auth.POST("/login", services.Auth.LoginUserHandler)
			auth.POST("/wallet", services.Auth.AuthenticateByWalletHandler)
			auth.POST("/refresh", services.Auth.RefreshTokenHandler)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(services.Auth.AuthMiddleware())
		{
			// User routes
			users := protected.Group("/users")
			{
				users.GET("/profile", services.Auth.GetProfileHandler)
				users.PUT("/profile", services.Auth.UpdateProfileHandler)
				users.POST("/change-password", services.Auth.ChangePasswordHandler)
				users.POST("/regenerate-api-key", services.Auth.RegenerateAPIKeyHandler)
			}

			// Grant routes
			grants := protected.Group("/grants")
			{
				grants.GET("", services.Grants.GetGrantsHandler)
				grants.POST("", services.Grants.CreateGrantHandler)
				grants.GET("/:id", services.Grants.GetGrantHandler)
				grants.PUT("/:id", services.Grants.UpdateGrantHandler)
				grants.DELETE("/:id", services.Grants.DeleteGrantHandler)
				grants.POST("/:id/submit", services.Grants.SubmitGrantHandler)
				grants.GET("/:id/applications", services.Grants.GetGrantApplicationsHandler)
				grants.GET("/stats", services.Grants.GetGrantStatsHandler)
			}

			// Voting routes
			voting := protected.Group("/voting")
			{
				voting.GET("/sessions", services.Voting.GetVotingSessionsHandler)
				voting.POST("/sessions", services.Voting.CreateVotingSessionHandler)
				voting.GET("/sessions/:id", services.Voting.GetVotingSessionHandler)
				voting.PUT("/sessions/:id", services.Voting.UpdateVotingSessionHandler)
				voting.DELETE("/sessions/:id", services.Voting.DeleteVotingSessionHandler)
				voting.POST("/sessions/:id/start", services.Voting.StartVotingSessionHandler)
				voting.POST("/sessions/:id/end", services.Voting.EndVotingSessionHandler)
				voting.POST("/sessions/:id/vote", services.Voting.VoteHandler)
				voting.GET("/sessions/:id/votes", services.Voting.GetVotesHandler)
				voting.GET("/sessions/:id/results", services.Voting.GetVotingResultsHandler)
				voting.GET("/stats", services.Voting.GetVotingStatsHandler)
			}

			// Distribution routes
			distributions := protected.Group("/distributions")
			{
				distributions.GET("", services.Distribution.GetDistributionsHandler)
				distributions.POST("", services.Distribution.CreateDistributionHandler)
				distributions.GET("/:id", services.Distribution.GetDistributionHandler)
				distributions.POST("/:id/execute", services.Distribution.ExecuteDistributionHandler)
				distributions.GET("/grant/:grantId", services.Distribution.GetGrantDistributionsHandler)
				distributions.GET("/recipient/:recipient", services.Distribution.GetRecipientDistributionsHandler)
				distributions.GET("/stats", services.Distribution.GetDistributionStatsHandler)
			}

			// Charity routes
			charity := protected.Group("/charity")
			{
				charity.GET("/projects", services.Charity.GetCharityProjectsHandler)
				charity.POST("/projects", services.Charity.CreateCharityProjectHandler)
				charity.GET("/projects/:id", services.Charity.GetCharityProjectHandler)
				charity.PUT("/projects/:id", services.Charity.UpdateCharityProjectHandler)
				charity.DELETE("/projects/:id", services.Charity.DeleteCharityProjectHandler)
				charity.POST("/projects/:id/complete", services.Charity.CompleteProjectHandler)
				charity.GET("/projects/:id/donations", services.Charity.GetProjectDonationsHandler)
				charity.POST("/donations", services.Charity.CreateDonationHandler)
				charity.GET("/donations", services.Charity.GetDonationsHandler)
				charity.GET("/donations/:id", services.Charity.GetDonationHandler)
				charity.GET("/donations/donor/:donor", services.Charity.GetDonorDonationsHandler)
				charity.GET("/stats", services.Charity.GetCharityStatsHandler)
			}

			// Admin routes (require admin role)
			admin := protected.Group("/admin")
			admin.Use(services.Auth.AdminMiddleware())
			{
				admin.GET("/users", services.Auth.GetUsersHandler)
				admin.GET("/users/:id", services.Auth.GetUserHandler)
				admin.PUT("/users/:id", services.Auth.UpdateUserHandler)
				admin.DELETE("/users/:id", services.Auth.DeleteUserHandler)
				admin.GET("/stats", services.Auth.GetUserStatsHandler)
			}

			// VELES EMPIRE Integrations routes
			integrations := protected.Group("/integrations")
			{
				// Arcadia ID
				integrations.POST("/arcadia-id/verify", services.Integrations.VerifyIdentityHandler)
				integrations.GET("/arcadia-id/:address", services.Integrations.GetIdentityInfoHandler)

				// Arcadia Pay
				integrations.POST("/arcadia-pay/payments", services.Integrations.CreatePaymentHandler)
				integrations.GET("/arcadia-pay/payments/:id", services.Integrations.GetPaymentStatusHandler)
				integrations.GET("/arcadia-pay/balance/:address", services.Integrations.GetBalanceHandler)

				// VELES Security
				integrations.GET("/security/scan/:hash", services.Integrations.ScanTransactionHandler)
				integrations.GET("/security/validate/:address", services.Integrations.ValidateAddressHandler)

				// Telegram
				integrations.POST("/telegram/notify", services.Integrations.SendNotificationHandler)
				integrations.POST("/telegram/grants/:grantId/notify", services.Integrations.SendGrantNotificationHandler)
			}
		}
	}
}

// Services holds all service instances
type Services struct {
	Auth         *AuthHandler
	Grants       *GrantsHandler
	Voting       *VotingHandler
	Distribution *DistributionHandler
	Charity      *CharityHandler
	Integrations *IntegrationsHandler
}

// healthCheck handles health check requests
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Arcadia Grants API is running",
	})
}
