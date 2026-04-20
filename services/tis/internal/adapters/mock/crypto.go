package mock

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// CryptographicAuthority is a mock implementation for local development.
// It generates self-signed certificates without a real HSM.
type CryptographicAuthority struct {
	mu   sync.Mutex
	keys map[string]*ecdsa.PrivateKey // maps certificate common name to private key
}

// NewCryptographicAuthority creates a mock crypto authority.
func NewCryptographicAuthority() *CryptographicAuthority {
	return &CryptographicAuthority{
		keys: make(map[string]*ecdsa.PrivateKey),
	}
}

func randomSerial() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}

// GenerateIntermediateCA creates a mock intermediate CA.
func (m *CryptographicAuthority) GenerateIntermediateCA(_ context.Context, mspID domain.MSPIdentifier) (*domain.CertificateHierarchy, error) {
	root, err := m.generateCert(string(mspID)+" Root", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("generate root cert: %w", err)
	}
	intermediate, err := m.generateCert(string(mspID)+" Intermediate", root, nil)
	if err != nil {
		return nil, fmt.Errorf("generate intermediate cert: %w", err)
	}
	return &domain.CertificateHierarchy{
		RootCertificate:         root.PEM,
		IntermediateCertificate: intermediate.PEM,
		IntermediateKeyID:       "mock-key-id",
	}, nil
}

// SignCertificate creates a mock end-entity certificate.
func (m *CryptographicAuthority) SignCertificate(_ context.Context, csr []byte, template domain.CertificateSigningParams) (*domain.Certificate, error) {
	serial, err := randomSerial()
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	csrPEM, _ := pem.Decode(csr)
	if csrPEM == nil {
		return nil, fmt.Errorf("failed to decode CSR PEM")
	}
	csrReq, err := x509.ParseCertificateRequest(csrPEM.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse CSR: %w", err)
	}
	if err := csrReq.CheckSignature(); err != nil {
		return nil, fmt.Errorf("CSR signature verification failed: %w", err)
	}

	cert, err := m.generateCert(template.EnrollmentID, nil, csrReq.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("generate cert: %w", err)
	}
	cert.SerialNumber = serial.String()
	cert.IdentityType = template.IdentityType
	return cert, nil
}

// RevokeCertificate creates a mock revocation entry.
func (m *CryptographicAuthority) RevokeCertificate(_ context.Context, serialNumber string, reason string) (*domain.RevocationEntry, error) {
	crlDER, err := m.generateMockCRL()
	if err != nil {
		return nil, fmt.Errorf("generate mock crl: %w", err)
	}
	return &domain.RevocationEntry{
		SerialNumber: serialNumber,
		Reason:       reason,
		CRL:          crlDER,
	}, nil
}

// GenerateCRL creates a mock CRL.
func (m *CryptographicAuthority) GenerateCRL(_ context.Context, _ domain.MSPIdentifier) ([]byte, error) {
	return m.generateMockCRL()
}

func (m *CryptographicAuthority) generateMockCRL() ([]byte, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate crl key: %w", err)
	}

	serial, err := randomSerial()
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	// Create a minimal self-signed CA certificate that can sign CRLs
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: "Mock CRL Issuer",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCRLSign | x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		SubjectKeyId:          []byte{1, 2, 3, 4},
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &priv.PublicKey, priv)
	if err != nil {
		return nil, fmt.Errorf("create crl issuer cert: %w", err)
	}
	issuer, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, fmt.Errorf("parse crl issuer cert: %w", err)
	}

	crlNumber, err := randomSerial()
	if err != nil {
		return nil, fmt.Errorf("generate crl number: %w", err)
	}

	crlTemplate := &x509.RevocationList{
		Number:     crlNumber,
		ThisUpdate: time.Now(),
		NextUpdate: time.Now().Add(24 * time.Hour),
	}
	crlDER, err := x509.CreateRevocationList(rand.Reader, crlTemplate, issuer, priv)
	if err != nil {
		return nil, fmt.Errorf("create crl: %w", err)
	}
	return crlDER, nil
}

func (m *CryptographicAuthority) generateCert(cn string, parent *domain.Certificate, pubKey any) (*domain.Certificate, error) {
	serial, err := randomSerial()
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	// Always generate a signing key; if pubKey is provided, it is used in the cert
	// and the signing key is discarded after signing (not stored).
	signingPriv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}

	certPubKey := pubKey
	if certPubKey == nil {
		certPubKey = &signingPriv.PublicKey
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour)
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: cn,
		},
		NotBefore: notBefore,
		NotAfter:  notAfter,
		KeyUsage:  x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
	}

	var parentCert *x509.Certificate
	var parentKey any = signingPriv
	if parent != nil {
		block, _ := pem.Decode([]byte(parent.PEM))
		if block == nil {
			return nil, fmt.Errorf("decode parent PEM failed")
		}
		parentCert, err = x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse parent certificate: %w", err)
		}
		// Retrieve the parent's private key from the mock store
		m.mu.Lock()
		parentPriv, ok := m.keys[parentCert.Subject.CommonName]
		m.mu.Unlock()
		if !ok {
			return nil, fmt.Errorf("parent private key not found for %s", parentCert.Subject.CommonName)
		}
		parentKey = parentPriv
	} else {
		parentCert = template
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, parentCert, certPubKey, parentKey)
	if err != nil {
		return nil, fmt.Errorf("create certificate: %w", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})

	// Store the private key for future signing operations only when we generated it
	if pubKey == nil {
		m.mu.Lock()
		m.keys[cn] = signingPriv
		m.mu.Unlock()
	}

	return &domain.Certificate{
		SerialNumber: serial.String(),
		PEM:          string(certPEM),
		NotAfter:     notAfter,
	}, nil
}

// Ensure interface compliance.
var _ domain.CryptographicAuthority = (*CryptographicAuthority)(nil)
