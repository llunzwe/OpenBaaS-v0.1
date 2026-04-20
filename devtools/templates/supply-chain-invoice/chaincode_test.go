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

func TestCreatePurchaseOrder_Success(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "buyer", "tenant1")
	if err := cc.CreatePurchaseOrder(ctx, "po1", "buyer1", "supplier1", 10000, "tenant1"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestCreatePurchaseOrder_DuplicateID(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "buyer", "tenant1")
	if err := cc.CreatePurchaseOrder(ctx, "po1", "buyer1", "supplier1", 10000, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.CreatePurchaseOrder(ctx, "po1", "buyer1", "supplier1", 10000, "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestCreatePurchaseOrder_InvalidInput(t *testing.T) {
	cc := &SupplyChainChaincode{}
	t.Run("empty id", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "t")
		if err := cc.CreatePurchaseOrder(ctx, "", "b1", "s1", 10000, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty buyerID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "t")
		if err := cc.CreatePurchaseOrder(ctx, "po1", "", "s1", 10000, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty supplierID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "t")
		if err := cc.CreatePurchaseOrder(ctx, "po1", "b1", "", 10000, "t"); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("empty tenantID", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "t")
		if err := cc.CreatePurchaseOrder(ctx, "po1", "b1", "s1", 10000, ""); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCreatePurchaseOrder_RoleAuth(t *testing.T) {
	cc := &SupplyChainChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "tenant1")
		if err := cc.CreatePurchaseOrder(ctx, "po2", "b1", "s1", 10000, "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.CreatePurchaseOrder(ctx, "po3", "b1", "s1", 10000, "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestCreateInvoice_DuplicateID(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "supplier", "tenant1")
	if err := cc.CreateInvoice(ctx, "inv1", "po1", "supplier1", 10000, 1500, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := cc.CreateInvoice(ctx, "inv1", "po1", "supplier1", 10000, 1500, "tenant1"); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestCreateInvoice_RoleAuth(t *testing.T) {
	cc := &SupplyChainChaincode{}
	t.Run("correct role succeeds", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "supplier", "tenant1")
		if err := cc.CreateInvoice(ctx, "inv2", "po1", "supplier1", 10000, 1500, "tenant1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		stub := newMockStub()
		ctx := newMockContext(stub, "buyer", "tenant1")
		if err := cc.CreateInvoice(ctx, "inv3", "po1", "supplier1", 10000, 1500, "tenant1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestConfirmDelivery_RoleAuth(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "buyer", "tenant1")
	if err := cc.CreatePurchaseOrder(ctx, "po4", "b1", "s1", 10000, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "supplier", "tenant1")
		if err := cc.ConfirmDelivery(ctx, "po4"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.ConfirmDelivery(ctx, "po4"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestPayInvoice_RoleAuth(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx := newMockContext(stub, "supplier", "tenant1")
	if err := cc.CreateInvoice(ctx, "inv4", "po1", "supplier1", 10000, 1500, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("correct role succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "buyer", "tenant1")
		if err := cc.PayInvoice(ctx, "inv4", "payref1"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("wrong role fails", func(t *testing.T) {
		ctx := newMockContext(stub, "farmer", "tenant1")
		if err := cc.PayInvoice(ctx, "inv4", "payref1"); err == nil {
			t.Fatal("expected role error")
		}
	})
}

func TestQueryOrder_TenantScope(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "buyer", "tenant1")
	if err := cc.CreatePurchaseOrder(ctx1, "po5", "b1", "s1", 10000, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "buyer", "tenant1")
		if _, err := cc.QueryOrder(ctx, "po5"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "buyer", "tenant2")
		if _, err := cc.QueryOrder(ctx, "po5"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}

func TestQueryInvoice_TenantScope(t *testing.T) {
	cc := &SupplyChainChaincode{}
	stub := newMockStub()
	ctx1 := newMockContext(stub, "supplier", "tenant1")
	if err := cc.CreateInvoice(ctx1, "inv5", "po1", "supplier1", 10000, 1500, "tenant1"); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	t.Run("same tenant succeeds", func(t *testing.T) {
		ctx := newMockContext(stub, "buyer", "tenant1")
		if _, err := cc.QueryInvoice(ctx, "inv5"); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
	t.Run("cross tenant blocked", func(t *testing.T) {
		ctx := newMockContext(stub, "buyer", "tenant2")
		if _, err := cc.QueryInvoice(ctx, "inv5"); err == nil {
			t.Fatal("expected tenant scope error")
		}
	})
}
