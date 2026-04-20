package domain

import (
	"context"
	"time"
)

// FabricClient is the interface to the Fabric Gateway SDK.
// In production this is backed by a real Hyperledger Fabric Gateway connection.
// See ADR-010 for the full integration plan.
type FabricClient interface {
	EvaluateTransaction(ctx context.Context, channelID, chaincodeID, function string, args [][]byte, targetPeers []string, timeout time.Duration) (*EvaluateResult, error)
	SubmitTransaction(ctx context.Context, channelID, chaincodeID, function string, args [][]byte, transient map[string][]byte, endorsingOrgs []string, endorsementTimeout, commitTimeout time.Duration, idempotencyKey string, gasLimit uint64) (*SubmitResult, error)
	GetTransactionStatus(ctx context.Context, channelID, txID string) (*TransactionStatusDetail, error)
	QueryBlock(ctx context.Context, channelID string, blockNumber uint64) (*BlockResult, error)
	QueryTransaction(ctx context.Context, channelID, txID string) (*TransactionQueryResult, error)
	QueryChaincode(ctx context.Context, channelID, chaincodeID, function string, args [][]byte) (*ChaincodeQueryResult, error)
	QueryState(ctx context.Context, channelID, chaincodeID, key, collection string) (*StateQueryResult, error)
	ChaincodeEvents(ctx context.Context, channelID, chaincodeID, eventName string, startBlock uint64) (<-chan *ChaincodeEvent, error)
	BlockEvents(ctx context.Context, channelID string, startBlock uint64) (<-chan *BlockEvent, error)
	FilteredBlockEvents(ctx context.Context, channelID string, startBlock uint64) (<-chan *FilteredBlockEvent, error)
}

// EvaluateResult holds the result of a read-only transaction evaluation.
type EvaluateResult struct {
	ResponsePayload []byte
	PeerMSPID       string
	ReadWriteSet    []byte
	LatencyMS       uint64
}

// SubmitResult holds the result of a submitted transaction.
type SubmitResult struct {
	TransactionID   string
	Status          string
	BlockNumber     string
	BlockHash       string
	ResponsePayload []byte
	Endorsements    []EndorsementDetail
	CommittedAt     time.Time
	CommitStatus    string
}

// EndorsementDetail describes a single endorsement.
type EndorsementDetail struct {
	MSPID     string
	Valid     bool
	Response  []byte
	LatencyMS uint64
}

// TransactionStatusDetail provides detailed transaction status.
type TransactionStatusDetail struct {
	TransactionID   string
	Status          string
	ValidationCode  string
	BlockNumber     uint64
	BlockHash       []byte
	CommittedAt     time.Time
	ResponsePayload []byte
	Endorsements    []EndorsementDetail
	CreatorMSPID    string
	GasConsumed     uint64
}

// BlockResult holds a queried block.
type BlockResult struct {
	BlockNumber       uint64
	BlockHash         []byte
	PreviousBlockHash []byte
	CommittedAt       time.Time
	TransactionCount  uint32
	RawBlock          []byte
}

// TransactionQueryResult holds a queried transaction.
type TransactionQueryResult struct {
	TransactionID   string
	ChaincodeID     string
	Function        string
	CreatorMSPID    string
	ValidationCode  string
	BlockNumber     uint64
	BlockHash       []byte
	CommittedAt     time.Time
	ResponsePayload []byte
}

// ChaincodeQueryResult holds a chaincode query result.
type ChaincodeQueryResult struct {
	ResponsePayload []byte
	PeerMSPID       string
}

// StateQueryResult holds a state query result.
type StateQueryResult struct {
	Key         string
	Value       []byte
	Version     []byte
	IsDelete    bool
	CommittedAt time.Time
}

// ChaincodeEvent represents a chaincode event.
type ChaincodeEvent struct {
	TransactionID string
	EventName     string
	Payload       []byte
	BlockNumber   uint64
	ChaincodeID   string
	CommittedAt   time.Time
}

// BlockEvent represents a block event.
type BlockEvent struct {
	BlockNumber       uint64
	BlockHash         []byte
	TransactionCount  uint32
	CommittedAt       time.Time
	PreviousBlockHash []byte
}

// FilteredTransactionEvent represents a filtered transaction event.
type FilteredTransactionEvent struct {
	TransactionID  string
	ValidationCode string
	Valid          bool
}

// FilteredBlockEvent represents a filtered block event.
type FilteredBlockEvent struct {
	BlockNumber  uint64
	BlockHash    []byte
	Transactions []FilteredTransactionEvent
}

// TenantClient proxies tenant operations to downstream services (TIS, Factory).
type TenantClient interface {
	GetTenant(ctx context.Context, tenantID string) (*TenantInfo, error)
	ListChannels(ctx context.Context, pageSize int32, pageToken string) ([]ChannelSummary, string, error)
	GetConnectionProfile(ctx context.Context, channelID, format string) ([]byte, error)
}

// TenantInfo holds tenant metadata.
type TenantInfo struct {
	ID        string
	Name      string
	MSPID     string
	Status    string
	CreatedAt time.Time
}

// ChannelSummary holds channel metadata.
type ChannelSummary struct {
	ChannelID        string
	Status           string
	MyMSPIDs         []string
	PeerEndpoints    []string
	OrdererEndpoints []string
	CreatedAt        time.Time
	Capabilities     map[string]string
}

// IdentityClient proxies identity operations to the TIS downstream service.
type IdentityClient interface {
	Authenticate(ctx context.Context, enrollmentID string, csr []byte, mspID, grantType string) (*TokenResult, error)
	RefreshToken(ctx context.Context, refreshToken, mspID string) (*TokenResult, error)
}

// TokenResult holds authentication tokens.
type TokenResult struct {
	AccessToken  string
	TokenType    string
	ExpiresIn    int64
	RefreshToken string
	Scope        string
}
