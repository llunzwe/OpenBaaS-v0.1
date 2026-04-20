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

func TestCreateBatch_Success(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx, "batch1", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestCreateBatch_DuplicateID(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx, "batch1", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.CreateBatch(ctx, "batch1", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestCreateBatch_InvalidInput(t *testing.T) {
	cc := &ProvenanceChaincode{}
	t.Run("empty id", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "t")
		if err := cc.CreateBatch(ctx, "", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty farmID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "t")
		if err := cc.CreateBatch(ctx, "b", "coffee", "", "farmer1", 100.0, "AA", "0,0", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty farmerID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "t")
		if err := cc.CreateBatch(ctx, "b", "coffee", "farm1", "", 100.0, "AA", "0,0", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "t")
		if err := cc.CreateBatch(ctx, "b", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", ""); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("negative quantity", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "t")
		if err := cc.CreateBatch(ctx, "b", "coffee", "farm1", "farmer1", -1.0, "AA", "0,0", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCreateBatch_RoleAuth(t *testing.T) {
	cc := &ProvenanceChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.CreateBatch(ctx, "batch2", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "exporter", "tenant1")
		if err := cc.CreateBatch(ctx, "batch3", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryBatch_TenantScope(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx1, "batch4", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "exporter", "tenant1")
		if _, err := cc.QueryBatch(ctx, "batch4"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "exporter", "tenant2")
		if _, err := cc.QueryBatch(ctx, "batch4"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}

func TestTransitionStage_Success(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx, "batch5", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.TransitionStage(ctx, "batch5", "processed", "actor1", "processor", "loc1", "notes"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestTransitionStage_RoleAuth(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx, "batch6", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "processor", "tenant1")
		if err := cc.TransitionStage(ctx, "batch6", "graded", "actor1", "processor", "loc1", "notes"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "certifier", "tenant1")
		if err := cc.TransitionStage(ctx, "batch6", "packed", "actor1", "processor", "loc1", "notes"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestAddCertification_RoleAuth(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx, "batch7", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "regulator", "tenant1")
		if err := cc.AddCertification(ctx, "batch7", "organic"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.AddCertification(ctx, "batch7", "fairtrade"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryBatchHistory_TenantScope(t *testing.T) {
	cc := &ProvenanceChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "farmer", "tenant1")
	if err := cc.CreateBatch(ctx1, "batch8", "coffee", "farm1", "farmer1", 100.0, "AA", "0,0", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.TransitionStage(ctx1, "batch8", "processed", "actor1", "processor", "loc1", "notes"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "exporter", "tenant1")
		if _, err := cc.QueryBatchHistory(ctx, "batch8"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "exporter", "tenant2")
		if _, err := cc.QueryBatchHistory(ctx, "batch8"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}
