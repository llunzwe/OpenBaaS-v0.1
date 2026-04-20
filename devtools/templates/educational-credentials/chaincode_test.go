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

func TestIssueCertificate_Success(t *testing.T) {
	cc := &CredentialsChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "institution", "tenant1")
	if err := cc.IssueCertificate(ctx, "cert1", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestIssueCertificate_DuplicateID(t *testing.T) {
	cc := &CredentialsChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "institution", "tenant1")
	if err := cc.IssueCertificate(ctx, "cert1", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.IssueCertificate(ctx, "cert1", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestIssueCertificate_InvalidInput(t *testing.T) {
	cc := &CredentialsChaincode{}
	t.Run("empty certID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "t")
		if err := cc.IssueCertificate(ctx, "", "s1", "Alice", "inst1", "CS", "degree", "A", 2023, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty studentID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "t")
		if err := cc.IssueCertificate(ctx, "c1", "", "Alice", "inst1", "CS", "degree", "A", 2023, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty institutionID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "t")
		if err := cc.IssueCertificate(ctx, "c1", "s1", "Alice", "", "CS", "degree", "A", 2023, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "t")
		if err := cc.IssueCertificate(ctx, "c1", "s1", "Alice", "inst1", "CS", "degree", "A", 2023, ""); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("negative year", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "t")
		if err := cc.IssueCertificate(ctx, "c1", "s1", "Alice", "inst1", "CS", "degree", "A", -1, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestIssueCertificate_RoleAuth(t *testing.T) {
	cc := &CredentialsChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "institution", "tenant1")
		if err := cc.IssueCertificate(ctx, "cert2", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.IssueCertificate(ctx, "cert3", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestRevokeCertificate_RoleAuth(t *testing.T) {
	cc := &CredentialsChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "institution", "tenant1")
	if err := cc.IssueCertificate(ctx, "cert4", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "institution", "tenant1")
		if err := cc.RevokeCertificate(ctx, "cert4", "reason"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.RevokeCertificate(ctx, "cert4", "reason"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestVerifyCertificate_TenantScope(t *testing.T) {
	cc := &CredentialsChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "institution", "tenant1")
	if err := cc.IssueCertificate(ctx1, "cert5", "student1", "Alice", "inst1", "CS", "degree", "A", 2023, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "institution", "tenant1")
		if _, err := cc.VerifyCertificate(ctx, "cert5"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "institution", "tenant2")
		if _, err := cc.VerifyCertificate(ctx, "cert5"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}
