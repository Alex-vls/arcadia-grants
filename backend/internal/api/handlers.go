package api

import (
	"net/http"
	"strconv"

	"arcadia-grants/internal/database"
	"arcadia-grants/internal/services"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterUserHandler handles user registration
func (h *AuthHandler) RegisterUserHandler(c *gin.Context) {
	var user database.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.authService.RegisterUser(c.Request.Context(), &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// LoginUserHandler handles user login
func (h *AuthHandler) LoginUserHandler(c *gin.Context) {
	var login struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.LoginUser(c.Request.Context(), login.Email, login.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// AuthenticateByWalletHandler handles wallet authentication
func (h *AuthHandler) AuthenticateByWalletHandler(c *gin.Context) {
	var auth struct {
		WalletAddress string `json:"wallet_address" binding:"required"`
		Signature     string `json:"signature" binding:"required"`
		Message       string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&auth); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.AuthenticateByWallet(c.Request.Context(), auth.WalletAddress, auth.Signature, auth.Message)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// RefreshTokenHandler handles token refresh
func (h *AuthHandler) RefreshTokenHandler(c *gin.Context) {
	// TODO: Implement token refresh logic
	c.JSON(http.StatusOK, gin.H{"message": "Token refreshed"})
}

// GetProfileHandler handles getting user profile
func (h *AuthHandler) GetProfileHandler(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := h.authService.GetUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateProfileHandler handles updating user profile
func (h *AuthHandler) UpdateProfileHandler(c *gin.Context) {
	userID := c.GetUint("user_id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.authService.UpdateUser(c.Request.Context(), userID, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

// ChangePasswordHandler handles password change
func (h *AuthHandler) ChangePasswordHandler(c *gin.Context) {
	userID := c.GetUint("user_id")
	var change struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&change); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userID, change.OldPassword, change.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

// RegenerateAPIKeyHandler handles API key regeneration
func (h *AuthHandler) RegenerateAPIKeyHandler(c *gin.Context) {
	userID := c.GetUint("user_id")
	apiKey, err := h.authService.RegenerateAPIKey(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"api_key": apiKey})
}

// GetUsersHandler handles getting all users (admin only)
func (h *AuthHandler) GetUsersHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, total, err := h.authService.GetUsers(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetUserHandler handles getting a specific user (admin only)
func (h *AuthHandler) GetUserHandler(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.authService.GetUser(c.Request.Context(), uint(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateUserHandler handles updating a user (admin only)
func (h *AuthHandler) UpdateUserHandler(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.authService.UpdateUser(c.Request.Context(), uint(userID), updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

// DeleteUserHandler handles deleting a user (admin only)
func (h *AuthHandler) DeleteUserHandler(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.authService.DeleteUser(c.Request.Context(), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// GetUserStatsHandler handles getting user statistics (admin only)
func (h *AuthHandler) GetUserStatsHandler(c *gin.Context) {
	stats, err := h.authService.GetUserStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// AuthMiddleware handles authentication middleware
func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement JWT token validation
		// For now, just set a mock user ID
		c.Set("user_id", uint(1))
		c.Next()
	}
}

// AdminMiddleware handles admin authorization middleware
func (h *AuthHandler) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement admin role validation
		c.Next()
	}
}

// GrantsHandler handles grant requests
type GrantsHandler struct {
	grantsService *services.GrantsService
}

// NewGrantsHandler creates a new grants handler
func NewGrantsHandler(grantsService *services.GrantsService) *GrantsHandler {
	return &GrantsHandler{
		grantsService: grantsService,
	}
}

// GetGrantsHandler handles getting grants
func (h *GrantsHandler) GetGrantsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	grants, total, err := h.grantsService.GetGrants(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"grants": grants,
		"total":  total,
		"page":   page,
		"limit":  limit,
	})
}

// CreateGrantHandler handles creating a grant
func (h *GrantsHandler) CreateGrantHandler(c *gin.Context) {
	var grant database.Grant
	if err := c.ShouldBindJSON(&grant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.grantsService.CreateGrant(c.Request.Context(), &grant); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"grant": grant})
}

// GetGrantHandler handles getting a specific grant
func (h *GrantsHandler) GetGrantHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	grant, err := h.grantsService.GetGrant(c.Request.Context(), uint(grantID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"grant": grant})
}

// UpdateGrantHandler handles updating a grant
func (h *GrantsHandler) UpdateGrantHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.grantsService.UpdateGrantByID(c.Request.Context(), uint(grantID), updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Grant updated successfully"})
}

// DeleteGrantHandler handles deleting a grant
func (h *GrantsHandler) DeleteGrantHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	if err := h.grantsService.DeleteGrant(c.Request.Context(), uint(grantID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Grant deleted successfully"})
}

// SubmitGrantHandler handles grant submission
func (h *GrantsHandler) SubmitGrantHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	if err := h.grantsService.SubmitGrant(c.Request.Context(), uint(grantID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Grant submitted successfully"})
}

// GetGrantApplicationsHandler handles getting grant applications
func (h *GrantsHandler) GetGrantApplicationsHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	applications, err := h.grantsService.GetGrantApplications(c.Request.Context(), uint(grantID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"applications": applications})
}

// GetGrantStatsHandler handles getting grant statistics
func (h *GrantsHandler) GetGrantStatsHandler(c *gin.Context) {
	stats, err := h.grantsService.GetGrantStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// VotingHandler handles voting requests
type VotingHandler struct {
	votingService *services.VotingService
}

// NewVotingHandler creates a new voting handler
func NewVotingHandler(votingService *services.VotingService) *VotingHandler {
	return &VotingHandler{
		votingService: votingService,
	}
}

// GetVotingSessionsHandler handles getting voting sessions
func (h *VotingHandler) GetVotingSessionsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	sessions, total, err := h.votingService.GetVotingSessions(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

// CreateVotingSessionHandler handles creating a voting session
func (h *VotingHandler) CreateVotingSessionHandler(c *gin.Context) {
	var session database.VotingSession
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.votingService.CreateVotingSession(c.Request.Context(), &session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"session": session})
}

// GetVotingSessionHandler handles getting a specific voting session
func (h *VotingHandler) GetVotingSessionHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	session, err := h.votingService.GetVotingSession(c.Request.Context(), uint(sessionID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"session": session})
}

// UpdateVotingSessionHandler handles updating a voting session
func (h *VotingHandler) UpdateVotingSessionHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.votingService.UpdateVotingSession(c.Request.Context(), uint(sessionID), updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Voting session updated successfully"})
}

// DeleteVotingSessionHandler handles deleting a voting session
func (h *VotingHandler) DeleteVotingSessionHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	if err := h.votingService.DeleteVotingSession(c.Request.Context(), uint(sessionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Voting session deleted successfully"})
}

// StartVotingSessionHandler handles starting a voting session
func (h *VotingHandler) StartVotingSessionHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	if err := h.votingService.StartVotingSession(c.Request.Context(), uint(sessionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Voting session started successfully"})
}

// EndVotingSessionHandler handles ending a voting session
func (h *VotingHandler) EndVotingSessionHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	if err := h.votingService.EndVotingSession(c.Request.Context(), uint(sessionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Voting session ended successfully"})
}

// VoteHandler handles voting
func (h *VotingHandler) VoteHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	var vote database.Vote
	if err := c.ShouldBindJSON(&vote); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vote.SessionID = uint(sessionID)

	if err := h.votingService.Vote(c.Request.Context(), &vote); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Vote submitted successfully"})
}

// GetVotesHandler handles getting votes for a session
func (h *VotingHandler) GetVotesHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	votes, err := h.votingService.GetVotes(c.Request.Context(), uint(sessionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"votes": votes})
}

// GetVotingResultsHandler handles getting voting results
func (h *VotingHandler) GetVotingResultsHandler(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	results, err := h.votingService.GetVotingResults(c.Request.Context(), uint(sessionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// GetVotingStatsHandler handles getting voting statistics
func (h *VotingHandler) GetVotingStatsHandler(c *gin.Context) {
	// Get grant ID from query parameter
	grantIDStr := c.Query("grant_id")
	if grantIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "grant_id parameter is required"})
		return
	}

	grantID, err := strconv.ParseUint(grantIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	stats, err := h.votingService.GetVotingStats(c.Request.Context(), uint(grantID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// DistributionHandler handles distribution requests
type DistributionHandler struct {
	distributionService *services.DistributionService
}

// NewDistributionHandler creates a new distribution handler
func NewDistributionHandler(distributionService *services.DistributionService) *DistributionHandler {
	return &DistributionHandler{
		distributionService: distributionService,
	}
}

// GetDistributionsHandler handles getting distributions
func (h *DistributionHandler) GetDistributionsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	distributions, total, err := h.distributionService.GetDistributions(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"distributions": distributions,
		"total":         total,
		"page":          page,
		"limit":         limit,
	})
}

// CreateDistributionHandler handles creating a distribution
func (h *DistributionHandler) CreateDistributionHandler(c *gin.Context) {
	var distribution database.Distribution
	if err := c.ShouldBindJSON(&distribution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.distributionService.CreateDistribution(c.Request.Context(), &distribution); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"distribution": distribution})
}

// GetDistributionHandler handles getting a specific distribution
func (h *DistributionHandler) GetDistributionHandler(c *gin.Context) {
	distributionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid distribution ID"})
		return
	}

	distribution, err := h.distributionService.GetDistribution(c.Request.Context(), uint(distributionID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"distribution": distribution})
}

// ExecuteDistributionHandler handles executing a distribution
func (h *DistributionHandler) ExecuteDistributionHandler(c *gin.Context) {
	distributionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid distribution ID"})
		return
	}

	if err := h.distributionService.ExecuteDistribution(c.Request.Context(), uint(distributionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Distribution executed successfully"})
}

// GetGrantDistributionsHandler handles getting distributions for a grant
func (h *DistributionHandler) GetGrantDistributionsHandler(c *gin.Context) {
	grantID, err := strconv.ParseUint(c.Param("grantId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid grant ID"})
		return
	}

	distributions, err := h.distributionService.GetGrantDistributions(c.Request.Context(), uint(grantID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"distributions": distributions})
}

// GetRecipientDistributionsHandler handles getting distributions for a recipient
func (h *DistributionHandler) GetRecipientDistributionsHandler(c *gin.Context) {
	recipient := c.Param("recipient")
	distributions, err := h.distributionService.GetRecipientDistributions(c.Request.Context(), recipient)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"distributions": distributions})
}

// GetDistributionStatsHandler handles getting distribution statistics
func (h *DistributionHandler) GetDistributionStatsHandler(c *gin.Context) {
	stats, err := h.distributionService.GetDistributionStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// CharityHandler handles charity requests
type CharityHandler struct {
	charityService *services.CharityService
}

// NewCharityHandler creates a new charity handler
func NewCharityHandler(charityService *services.CharityService) *CharityHandler {
	return &CharityHandler{
		charityService: charityService,
	}
}

// GetCharityProjectsHandler handles getting charity projects
func (h *CharityHandler) GetCharityProjectsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	projects, total, err := h.charityService.GetCharityProjects(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"projects": projects,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

// CreateCharityProjectHandler handles creating a charity project
func (h *CharityHandler) CreateCharityProjectHandler(c *gin.Context) {
	var project database.CharityProject
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.charityService.CreateCharityProject(c.Request.Context(), &project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"project": project})
}

// GetCharityProjectHandler handles getting a specific charity project
func (h *CharityHandler) GetCharityProjectHandler(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	project, err := h.charityService.GetCharityProject(c.Request.Context(), uint(projectID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"project": project})
}

// UpdateCharityProjectHandler handles updating a charity project
func (h *CharityHandler) UpdateCharityProjectHandler(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.charityService.UpdateCharityProject(c.Request.Context(), uint(projectID), updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Charity project updated successfully"})
}

// DeleteCharityProjectHandler handles deleting a charity project
func (h *CharityHandler) DeleteCharityProjectHandler(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	if err := h.charityService.DeleteCharityProject(c.Request.Context(), uint(projectID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Charity project deleted successfully"})
}

// CompleteProjectHandler handles completing a charity project
func (h *CharityHandler) CompleteProjectHandler(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	if err := h.charityService.CompleteProject(c.Request.Context(), uint(projectID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Project completed successfully"})
}

// GetProjectDonationsHandler handles getting donations for a project
func (h *CharityHandler) GetProjectDonationsHandler(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	donations, err := h.charityService.GetProjectDonations(c.Request.Context(), uint(projectID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"donations": donations})
}

// CreateDonationHandler handles creating a donation
func (h *CharityHandler) CreateDonationHandler(c *gin.Context) {
	var donation database.Donation
	if err := c.ShouldBindJSON(&donation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.charityService.CreateDonation(c.Request.Context(), &donation); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"donation": donation})
}

// GetDonationsHandler handles getting donations
func (h *CharityHandler) GetDonationsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	donations, total, err := h.charityService.GetDonations(c.Request.Context(), nil, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"donations": donations,
		"total":     total,
		"page":      page,
		"limit":     limit,
	})
}

// GetDonationHandler handles getting a specific donation
func (h *CharityHandler) GetDonationHandler(c *gin.Context) {
	donationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid donation ID"})
		return
	}

	donation, err := h.charityService.GetDonation(c.Request.Context(), uint(donationID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"donation": donation})
}

// GetDonorDonationsHandler handles getting donations from a donor
func (h *CharityHandler) GetDonorDonationsHandler(c *gin.Context) {
	donor := c.Param("donor")
	donations, err := h.charityService.GetDonorDonations(c.Request.Context(), donor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"donations": donations})
}

// GetCharityStatsHandler handles getting charity statistics
func (h *CharityHandler) GetCharityStatsHandler(c *gin.Context) {
	stats, err := h.charityService.GetCharityStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}
