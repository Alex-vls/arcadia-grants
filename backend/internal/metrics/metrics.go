package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// Grants metrics
	GrantsCreated = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_created_total",
			Help: "Total number of grants created",
		},
		[]string{"grant_type", "status"},
	)

	GrantsFunded = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_funded_total",
			Help: "Total number of grants funded",
		},
		[]string{"grant_type"},
	)

	GrantsAmount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_amount_total",
			Help: "Total amount of grants in wei",
		},
		[]string{"grant_type", "status"},
	)

	// Voting metrics
	VotesCast = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_votes_total",
			Help: "Total number of votes cast",
		},
		[]string{"grant_id", "approved"},
	)

	VotingSessions = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_voting_sessions_total",
			Help: "Total number of voting sessions",
		},
		[]string{"status"},
	)

	// Distribution metrics
	DistributionsExecuted = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_distributions_total",
			Help: "Total number of distributions executed",
		},
		[]string{"status"},
	)

	DistributionsAmount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_distributions_amount_total",
			Help: "Total amount distributed in wei",
		},
		[]string{"status"},
	)

	CharityAmount = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "arcadia_grants_charity_amount_total",
			Help: "Total amount sent to charity in wei",
		},
	)

	// Charity metrics
	CharityProjects = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_charity_projects_total",
			Help: "Total number of charity projects",
		},
		[]string{"status"},
	)

	DonationsReceived = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_donations_total",
			Help: "Total number of donations received",
		},
		[]string{"project_id", "anonymous"},
	)

	DonationsAmount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_donations_amount_total",
			Help: "Total amount of donations in wei",
		},
		[]string{"project_id"},
	)

	// User metrics
	UsersRegistered = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "arcadia_grants_users_registered_total",
			Help: "Total number of users registered",
		},
	)

	UsersActive = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "arcadia_grants_users_active",
			Help: "Number of active users",
		},
	)

	// API metrics
	APIRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_api_requests_total",
			Help: "Total number of API requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	APIRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "arcadia_grants_api_request_duration_seconds",
			Help:    "API request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Blockchain metrics
	BlockchainTransactions = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "arcadia_grants_blockchain_transactions_total",
			Help: "Total number of blockchain transactions",
		},
		[]string{"contract", "method", "status"},
	)

	BlockchainTransactionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "arcadia_grants_blockchain_transaction_duration_seconds",
			Help:    "Blockchain transaction duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"contract", "method"},
	)

	// Database metrics
	DatabaseConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "arcadia_grants_database_connections",
			Help: "Number of active database connections",
		},
	)

	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "arcadia_grants_database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)

	// Cache metrics
	CacheHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "arcadia_grants_cache_hits_total",
			Help: "Total number of cache hits",
		},
	)

	CacheMisses = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "arcadia_grants_cache_misses_total",
			Help: "Total number of cache misses",
		},
	)

	CacheSize = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "arcadia_grants_cache_size",
			Help: "Current cache size",
		},
	)
)

// SetupMetrics initializes all metrics
func SetupMetrics() {
	// Metrics are automatically registered when created with promauto
	// This function can be used for any additional setup if needed
}

// RecordGrantCreated records a grant creation
func RecordGrantCreated(grantType, status string) {
	GrantsCreated.WithLabelValues(grantType, status).Inc()
}

// RecordGrantFunded records a grant funding
func RecordGrantFunded(grantType string) {
	GrantsFunded.WithLabelValues(grantType).Inc()
}

// RecordGrantAmount records a grant amount
func RecordGrantAmount(grantType, status string, amount float64) {
	GrantsAmount.WithLabelValues(grantType, status).Add(amount)
}

// RecordVoteCast records a vote
func RecordVoteCast(grantID string, approved bool) {
	VotesCast.WithLabelValues(grantID, fmt.Sprintf("%t", approved)).Inc()
}

// RecordVotingSession records a voting session
func RecordVotingSession(status string) {
	VotingSessions.WithLabelValues(status).Inc()
}

// RecordDistributionExecuted records a distribution execution
func RecordDistributionExecuted(status string) {
	DistributionsExecuted.WithLabelValues(status).Inc()
}

// RecordDistributionAmount records a distribution amount
func RecordDistributionAmount(status string, amount float64) {
	DistributionsAmount.WithLabelValues(status).Add(amount)
}

// RecordCharityAmount records charity amount
func RecordCharityAmount(amount float64) {
	CharityAmount.Add(amount)
}

// RecordCharityProject records a charity project
func RecordCharityProject(status string) {
	CharityProjects.WithLabelValues(status).Inc()
}

// RecordDonationReceived records a donation
func RecordDonationReceived(projectID string, anonymous bool) {
	DonationsReceived.WithLabelValues(projectID, fmt.Sprintf("%t", anonymous)).Inc()
}

// RecordDonationAmount records a donation amount
func RecordDonationAmount(projectID string, amount float64) {
	DonationsAmount.WithLabelValues(projectID).Add(amount)
}

// RecordUserRegistered records a user registration
func RecordUserRegistered() {
	UsersRegistered.Inc()
}

// SetUsersActive sets the number of active users
func SetUsersActive(count float64) {
	UsersActive.Set(count)
}

// RecordAPIRequest records an API request
func RecordAPIRequest(method, endpoint, status string) {
	APIRequests.WithLabelValues(method, endpoint, status).Inc()
}

// RecordAPIRequestDuration records API request duration
func RecordAPIRequestDuration(method, endpoint string, duration float64) {
	APIRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
}

// RecordBlockchainTransaction records a blockchain transaction
func RecordBlockchainTransaction(contract, method, status string) {
	BlockchainTransactions.WithLabelValues(contract, method, status).Inc()
}

// RecordBlockchainTransactionDuration records blockchain transaction duration
func RecordBlockchainTransactionDuration(contract, method string, duration float64) {
	BlockchainTransactionDuration.WithLabelValues(contract, method).Observe(duration)
}

// SetDatabaseConnections sets the number of database connections
func SetDatabaseConnections(count float64) {
	DatabaseConnections.Set(count)
}

// RecordDatabaseQueryDuration records database query duration
func RecordDatabaseQueryDuration(operation string, duration float64) {
	DatabaseQueryDuration.WithLabelValues(operation).Observe(duration)
}

// RecordCacheHit records a cache hit
func RecordCacheHit() {
	CacheHits.Inc()
}

// RecordCacheMiss records a cache miss
func RecordCacheMiss() {
	CacheMisses.Inc()
}

// SetCacheSize sets the cache size
func SetCacheSize(size float64) {
	CacheSize.Set(size)
}
