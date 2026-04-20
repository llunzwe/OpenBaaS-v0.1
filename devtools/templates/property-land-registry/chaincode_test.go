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

func TestRegisterDeed_Success(t *testing.T) {
	cc := &LandRegistryChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "registrar", "tenant1")
	if err := cc.RegisterDeed(ctx, "deed1", "prop1", "owner1", "Alice", 500, "districtA", "provinceB", "2023-01-01", "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestRegisterDeed_DuplicateID(t *testing.T) {
	cc := &LandRegistryChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "registrar", "tenant1")
	if err := cc.RegisterDeed(ctx, "deed1", "prop1", "owner1", "Alice", 500, "districtA", "provinceB", "2023-01-01", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.RegisterDeed(ctx, "deed1", "prop1", "owner1", "Alice", 500, "districtA", "provinceB", "2023-01-01", "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestRegisterDeed_InvalidInput(t *testing.T) {
	cc := &LandRegistryChaincode{}
	t.Run("empty deedNumber", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "registrar", "t")
		if err := cc.RegisterDeed(ctx, "", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty propertyID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "registrar", "t")
		if err := cc.RegisterDeed(ctx, "d1", "", "owner1", "Alice", 500, "d", "p", "2023-01-01", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty ownerID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "registrar", "t")
		if err := cc.RegisterDeed(ctx, "d1", "prop1", "", "Alice", 500, "d", "p", "2023-01-01", "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "registrar", "t")
		if err := cc.RegisterDeed(ctx, "d1", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", ""); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestRegisterDeed_RoleAuth(t *testing.T) {
	cc := &LandRegistryChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "registrar", "tenant1")
		if err := cc.RegisterDeed(ctx, "deed2", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.RegisterDeed(ctx, "deed3", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestTransferProperty_RoleAuth(t *testing.T) {
	cc := &LandRegistryChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "registrar", "tenant1")
	if err := cc.RegisterDeed(ctx, "deed4", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "registrar", "tenant1")
		if err := cc.TransferProperty(ctx, "deed4", "owner1", "owner2", "Bob", "registrar1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.TransferProperty(ctx, "deed4", "owner2", "owner3", "Charlie", "registrar1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryDeed_TenantScope(t *testing.T) {
	cc := &LandRegistryChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "registrar", "tenant1")
	if err := cc.RegisterDeed(ctx1, "deed5", "prop1", "owner1", "Alice", 500, "d", "p", "2023-01-01", "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "registrar", "tenant1")
		if _, err := cc.QueryDeed(ctx, "deed5"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "registrar", "tenant2")
		if _, err := cc.QueryDeed(ctx, "deed5"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}
