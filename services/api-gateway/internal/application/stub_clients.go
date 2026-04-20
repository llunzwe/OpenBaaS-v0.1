package application

import (
	"context"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

// StubFabricClient is a stub implementation of domain.FabricClient that returns mock data.
// This is a temporary placeholder until the real Fabric Gateway client is wired.
// See ADR-010 for the full integration plan.
type StubFabricClient struct{}

// NewStubFabricClient creates a new StubFabricClient.
func NewStubFabricClient() *StubFabricClient { return &StubFabricClient{} }

// EvaluateTransaction returns a mock evaluation result.
func (s *StubFabricClient) EvaluateTransaction(_ context.Context, channelID, chaincodeID, function string, args [][]byte, _ []string, _ time.Duration) (*domain.EvaluateResult, error) {
	return &domain.EvaluateResult{
		ResponsePayload: []byte(fmt.Sprintf(`{"channel":"%s","chaincode":"%s","function":"%s","args_count":%d}`, channelID, chaincodeID, function, len(args))),
		PeerMSPID:       "Org1MSP",
		ReadWriteSet:    nil,
		LatencyMS:       12,
	}, nil
}

// SubmitTransaction returns a mock submit result.
func (s *StubFabricClient) SubmitTransaction(_ context.Context, channelID, chaincodeID, function string, args [][]byte, _ map[string][]byte, _ []string, _, _ time.Duration, idempotencyKey string, _ uint64) (*domain.SubmitResult, error) {
	txID := idempotencyKey
	if txID == "" {
		txID = fmt.Sprintf("mock-tx-%d", time.Now().UnixNano())
	}
	return &domain.SubmitResult{
		TransactionID:   txID,
		Status:          "COMMITTED",
		BlockNumber:     "42",
		BlockHash:       "mock-block-hash",
		ResponsePayload: []byte(fmt.Sprintf(`{"channel":"%s","chaincode":"%s","function":"%s"}`, channelID, chaincodeID, function)),
		Endorsements: []domain.EndorsementDetail{
			{MSPID: "Org1MSP", Valid: true, Response: []byte("ok"), LatencyMS: 15},
			{MSPID: "Org2MSP", Valid: true, Response: []byte("ok"), LatencyMS: 18},
		},
		CommittedAt:  time.Now().UTC(),
		CommitStatus: "VALID",
	}, nil
}

// GetTransactionStatus returns a mock transaction status.
func (s *StubFabricClient) GetTransactionStatus(_ context.Context, _, txID string) (*domain.TransactionStatusDetail, error) {
	return &domain.TransactionStatusDetail{
		TransactionID:   txID,
		Status:          "COMMITTED",
		ValidationCode:  "VALID",
		BlockNumber:     42,
		BlockHash:       []byte("mock-block-hash"),
		CommittedAt:     time.Now().UTC(),
		ResponsePayload: []byte(`{"status":"committed"}`),
		Endorsements: []domain.EndorsementDetail{
			{MSPID: "Org1MSP", Valid: true, Response: []byte("ok"), LatencyMS: 15},
		},
		CreatorMSPID: "Org1MSP",
		GasConsumed:  0,
	}, nil
}

// QueryBlock returns a mock block.
func (s *StubFabricClient) QueryBlock(_ context.Context, _ string, blockNumber uint64) (*domain.BlockResult, error) {
	return &domain.BlockResult{
		BlockNumber:       blockNumber,
		BlockHash:         []byte("mock-block-hash"),
		PreviousBlockHash: []byte("mock-prev-hash"),
		CommittedAt:       time.Now().UTC(),
		TransactionCount:  3,
		RawBlock:          []byte("mock-raw-block"),
	}, nil
}

// QueryTransaction returns a mock transaction.
func (s *StubFabricClient) QueryTransaction(_ context.Context, _, txID string) (*domain.TransactionQueryResult, error) {
	return &domain.TransactionQueryResult{
		TransactionID:   txID,
		ChaincodeID:     "mock-cc",
		Function:        "mockFn",
		CreatorMSPID:    "Org1MSP",
		ValidationCode:  "VALID",
		BlockNumber:     42,
		BlockHash:       []byte("mock-block-hash"),
		CommittedAt:     time.Now().UTC(),
		ResponsePayload: []byte(`{"result":"mock"}`),
	}, nil
}

// QueryChaincode returns a mock chaincode query result.
func (s *StubFabricClient) QueryChaincode(_ context.Context, channelID, chaincodeID, function string, _ [][]byte) (*domain.ChaincodeQueryResult, error) {
	return &domain.ChaincodeQueryResult{
		ResponsePayload: []byte(fmt.Sprintf(`{"channel":"%s","chaincode":"%s","function":"%s"}`, channelID, chaincodeID, function)),
		PeerMSPID:       "Org1MSP",
	}, nil
}

// QueryState returns a mock state query result.
func (s *StubFabricClient) QueryState(_ context.Context, _, _, key, _ string) (*domain.StateQueryResult, error) {
	return &domain.StateQueryResult{
		Key:         key,
		Value:       []byte(`"mock-value"`),
		Version:     []byte("1"),
		IsDelete:    false,
		CommittedAt: time.Now().UTC(),
	}, nil
}

// ChaincodeEvents returns a mock channel with a single event.
func (s *StubFabricClient) ChaincodeEvents(ctx context.Context, _, _, _ string, _ uint64) (<-chan *domain.ChaincodeEvent, error) {
	ch := make(chan *domain.ChaincodeEvent)
	go func() {
		defer close(ch)
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
			ch <- &domain.ChaincodeEvent{
				TransactionID: "mock-tx-1",
				EventName:     "MockEvent",
				Payload:       []byte(`{"data":"mock"}`),
				BlockNumber:   1,
				ChaincodeID:   "mock-cc",
				CommittedAt:   time.Now().UTC(),
			}
		}
	}()
	return ch, nil
}

// BlockEvents returns a mock channel with a single block event.
func (s *StubFabricClient) BlockEvents(ctx context.Context, _ string, _ uint64) (<-chan *domain.BlockEvent, error) {
	ch := make(chan *domain.BlockEvent)
	go func() {
		defer close(ch)
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
			ch <- &domain.BlockEvent{
				BlockNumber:       1,
				BlockHash:         []byte("mock-hash"),
				TransactionCount:  2,
				CommittedAt:       time.Now().UTC(),
				PreviousBlockHash: []byte("mock-prev"),
			}
		}
	}()
	return ch, nil
}

// FilteredBlockEvents returns a mock channel with a single filtered block event.
func (s *StubFabricClient) FilteredBlockEvents(ctx context.Context, _ string, _ uint64) (<-chan *domain.FilteredBlockEvent, error) {
	ch := make(chan *domain.FilteredBlockEvent)
	go func() {
		defer close(ch)
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
			ch <- &domain.FilteredBlockEvent{
				BlockNumber: 1,
				BlockHash:   []byte("mock-hash"),
				Transactions: []domain.FilteredTransactionEvent{
					{TransactionID: "mock-tx-1", ValidationCode: "VALID", Valid: true},
				},
			}
		}
	}()
	return ch, nil
}

// StubTenantClient is a stub implementation of domain.TenantClient.
type StubTenantClient struct{}

// NewStubTenantClient creates a new StubTenantClient.
func NewStubTenantClient() *StubTenantClient { return &StubTenantClient{} }

// GetTenant returns a mock tenant.
func (s *StubTenantClient) GetTenant(_ context.Context, tenantID string) (*domain.TenantInfo, error) {
	return &domain.TenantInfo{
		ID:        tenantID,
		Name:      "Mock Tenant",
		MSPID:     "Org1MSP",
		Status:    "ACTIVE",
		CreatedAt: time.Now().UTC().Add(-24 * time.Hour),
	}, nil
}

// ListChannels returns mock channels.
func (s *StubTenantClient) ListChannels(_ context.Context, pageSize int32, pageToken string) ([]domain.ChannelSummary, string, error) {
	channels := []domain.ChannelSummary{
		{
			ChannelID:        "channel-1",
			Status:           "ACTIVE",
			MyMSPIDs:         []string{"Org1MSP"},
			PeerEndpoints:    []string{"peer1:7051"},
			OrdererEndpoints: []string{"orderer1:7050"},
			CreatedAt:        time.Now().UTC().Add(-24 * time.Hour),
			Capabilities:     map[string]string{"V2_0": "true"},
		},
	}
	return channels, "", nil
}

// GetConnectionProfile returns a mock connection profile.
func (s *StubTenantClient) GetConnectionProfile(_ context.Context, channelID, format string) ([]byte, error) {
	profile := fmt.Sprintf(`{"channel_id":"%s","format":"%s","peers":["peer1:7051"]}`, channelID, format)
	return []byte(profile), nil
}

// StubIdentityClient is a stub implementation of domain.IdentityClient.
type StubIdentityClient struct {
	secret string
}

// NewStubIdentityClient creates a new StubIdentityClient.
func NewStubIdentityClient(secret string) *StubIdentityClient {
	return &StubIdentityClient{secret: secret}
}

// Authenticate returns mock authentication tokens.
func (s *StubIdentityClient) Authenticate(_ context.Context, enrollmentID string, _ []byte, mspID, grantType string) (*domain.TokenResult, error) {
	return &domain.TokenResult{
		AccessToken:  fmt.Sprintf("mock-access-token-%s", enrollmentID),
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: fmt.Sprintf("mock-refresh-token-%s", enrollmentID),
		Scope:        mspID + ":" + grantType,
	}, nil
}

// RefreshToken returns mock refreshed tokens.
func (s *StubIdentityClient) RefreshToken(_ context.Context, refreshToken, mspID string) (*domain.TokenResult, error) {
	return &domain.TokenResult{
		AccessToken:  "mock-refreshed-access-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: refreshToken,
		Scope:        mspID,
	}, nil
}
