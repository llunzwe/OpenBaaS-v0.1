package main

import (
	"crypto/x509"
	"testing"

	"github.com/golang/protobuf/ptypes/timestamp"
	"github.com/hyperledger/fabric-chaincode-go/shimtest"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type MockClientIdentity struct {
	ID_        string
	MSPID_     string
	RoleAttr   string
	TenantAttr string
}

func (m *MockClientIdentity) GetID() (string, error)                                    { return m.ID_, nil }
func (m *MockClientIdentity) GetMSPID() (string, error)                                 { return m.MSPID_, nil }
func (m *MockClientIdentity) AssertAttributeValue(_, _ string) error                    { return nil }
func (m *MockClientIdentity) GetX509Certificate() (*x509.Certificate, error)            { return nil, nil }
func (m *MockClientIdentity) GetAttributeValue(attrName string) (string, bool, error) {
	if attrName == "role" {
		return m.RoleAttr, m.RoleAttr != "", nil
	}
	if attrName == "tenantId" {
		return m.TenantAttr, m.TenantAttr != "", nil
	}
	return "", false, nil
}

func newMockStub() *shimtest.MockStub {
	stub := shimtest.NewMockStub("test", nil)
	stub.TxTimestamp = &timestamp.Timestamp{Seconds: 1609459200}
	stub.MockTransactionStart("tx1")
	return stub
}

func newMockContext(stub *shimtest.MockStub, role, tenantID string) contractapi.TransactionContextInterface {
	ctx := &contractapi.TransactionContext{}
	ctx.SetStub(stub)
	ctx.SetClientIdentity(&MockClientIdentity{RoleAttr: role, TenantAttr: tenantID})
	return ctx
}

func TestRecordTransaction_Success(t *testing.T) {
	cc := &ReconciliationChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "mobile_money_provider", "tenant1")
	if err := cc.RecordTransaction(ctx, "tx1", "ecocash", "sender1", "receiver1", 1000, "ref1", "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestRecordTransaction_DuplicateID(t *testing.T) {
	cc := &ReconciliationChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "mobile_money_provider", "tenant1")
	if err := cc.RecordTransaction(ctx, "tx1", "ecocash", "sender1", "receiver1", 1000, "ref1", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.RecordTransaction(ctx, "tx1", "ecocash", "sender1", "receiver1", 1000, "ref1", "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestRecordTransaction_InvalidInput(t *testing.T) {
	cc := &ReconciliationChaincode{}
	t.Run("empty txID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "mobile_money_provider", "t")
		if err := cc.RecordTransaction(ctx, "", "ecocash", "s1", "r1", 1000, "ref", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty provider", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "mobile_money_provider", "t")
		if err := cc.RecordTransaction(ctx, "tx1", "", "s1", "r1", 1000, "ref", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "mobile_money_provider", "t")
		if err := cc.RecordTransaction(ctx, "tx1", "ecocash", "s1", "r1", 1000, "ref", ""); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestRecordTransaction_RoleAuth(t *testing.T) {
	cc := &ReconciliationChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "mobile_money_provider", "tenant1")
		if err := cc.RecordTransaction(ctx, "tx2", "ecocash", "s1", "r1", 1000, "ref", "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.RecordTransaction(ctx, "tx3", "ecocash", "s1", "r1", 1000, "ref", "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestMatchTransaction_RoleAuth(t *testing.T) {
	cc := &ReconciliationChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "mobile_money_provider", "tenant1")
	if err := cc.RecordTransaction(ctx, "tx4", "ecocash", "s1", "r1", 1000, "ref", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "merchant", "tenant1")
		if err := cc.MatchTransaction(ctx, "tx4", "cptx1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.MatchTransaction(ctx, "tx4", "cptx1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestDisputeTransaction_RoleAuth(t *testing.T) {
	cc := &ReconciliationChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "mobile_money_provider", "tenant1")
	if err := cc.RecordTransaction(ctx, "tx5", "ecocash", "s1", "r1", 1000, "ref", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "merchant", "tenant1")
		if err := cc.DisputeTransaction(ctx, "tx5", "reason"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.DisputeTransaction(ctx, "tx5", "reason"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryTransaction_TenantScope(t *testing.T) {
	cc := &ReconciliationChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "mobile_money_provider", "tenant1")
	if err := cc.RecordTransaction(ctx1, "tx6", "ecocash", "s1", "r1", 1000, "ref", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "merchant", "tenant1")
		if _, err := cc.QueryTransaction(ctx, "tx6"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "merchant", "tenant2")
		if _, err := cc.QueryTransaction(ctx, "tx6"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}
