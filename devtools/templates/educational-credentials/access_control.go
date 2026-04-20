package main

import (
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// getCallerOrg returns the caller's MSP ID
func getCallerOrg(ctx contractapi.TransactionContextInterface) (string, error) {
	return ctx.GetClientIdentity().GetMSPID()
}

// getCallerID returns the caller's identity identifier
func getCallerID(ctx contractapi.TransactionContextInterface) (string, error) {
	id, err := ctx.GetClientIdentity().GetID()
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(id, "x509::"), nil
}

// assertRole checks that the caller has one of the allowed roles.
// Role is derived from an attribute "role" in the caller's certificate.
func assertRole(ctx contractapi.TransactionContextInterface, allowed ...Role) error {
	roleAttr, found, err := ctx.GetClientIdentity().GetAttributeValue("role")
	if err != nil {
		return fmt.Errorf("failed to read role attribute: %w", err)
	}
	if !found {
		return fmt.Errorf("role attribute not found in certificate")
	}
	for _, r := range allowed {
		if Role(roleAttr) == r {
			return nil
		}
	}
	return fmt.Errorf("caller role %q not authorized for this operation", roleAttr)
}

// assertTenantScope ensures that the caller operates within the same tenant.
// Tenant is derived from an attribute "tenantId" in the caller's certificate.
func assertTenantScope(ctx contractapi.TransactionContextInterface, resourceTenantID string) error {
	tenantAttr, found, err := ctx.GetClientIdentity().GetAttributeValue("tenantId")
	if err != nil {
		return fmt.Errorf("failed to read tenantId attribute: %w", err)
	}
	if !found {
		return fmt.Errorf("tenantId attribute not found in certificate")
	}
	if tenantAttr != resourceTenantID {
		return fmt.Errorf("cross-tenant access denied: caller tenant %q vs resource tenant %q", tenantAttr, resourceTenantID)
	}
	return nil
}
