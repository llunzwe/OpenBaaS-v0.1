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

func TestCreateRecord_Success(t *testing.T) {
	cc := &HealthcareChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "healthcare_provider", "tenant1")
	if err := cc.CreateRecord(ctx, "rec1", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestCreateRecord_DuplicateID(t *testing.T) {
	cc := &HealthcareChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "healthcare_provider", "tenant1")
	if err := cc.CreateRecord(ctx, "rec1", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.CreateRecord(ctx, "rec1", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestCreateRecord_InvalidInput(t *testing.T) {
	cc := &HealthcareChaincode{}
	t.Run("empty recordID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "healthcare_provider", "t")
		if err := cc.CreateRecord(ctx, "", "p1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty patientID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "healthcare_provider", "t")
		if err := cc.CreateRecord(ctx, "r1", "", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty providerID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "healthcare_provider", "t")
		if err := cc.CreateRecord(ctx, "r1", "p1", "Bob", "", "flu", "rest", "2023-01-01", []string{"med1"}, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "healthcare_provider", "t")
		if err := cc.CreateRecord(ctx, "r1", "p1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, ""); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCreateRecord_RoleAuth(t *testing.T) {
	cc := &HealthcareChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "healthcare_provider", "tenant1")
		if err := cc.CreateRecord(ctx, "rec2", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.CreateRecord(ctx, "rec3", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestRevokeConsent_RoleAuth(t *testing.T) {
	cc := &HealthcareChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "healthcare_provider", "tenant1")
	if err := cc.CreateRecord(ctx, "rec4", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "patient", "tenant1")
		if err := cc.RevokeConsent(ctx, "rec4"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.RevokeConsent(ctx, "rec4"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryRecord_TenantScope(t *testing.T) {
	cc := &HealthcareChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "healthcare_provider", "tenant1")
	if err := cc.CreateRecord(ctx1, "rec5", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "healthcare_provider", "tenant1")
		if _, err := cc.QueryRecord(ctx, "rec5"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "healthcare_provider", "tenant2")
		if _, err := cc.QueryRecord(ctx, "rec5"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}

func TestQueryRecord_RevokedConsent(t *testing.T) {
	cc := &HealthcareChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "healthcare_provider", "tenant1")
	if err := cc.CreateRecord(ctx1, "rec6", "patient1", "Bob", "prov1", "flu", "rest", "2023-01-01", []string{"med1"}, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	ctx2 := newMockContext(stub, "patient", "tenant1")
	if err := cc.RevokeConsent(ctx2, "rec6"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	ctx3 := newMockContext(stub, "healthcare_provider", "tenant1")
	if _, err := cc.QueryRecord(ctx3, "rec6"); err == nil {
		t.Fatal("expected consent revoked error")
	}
}
