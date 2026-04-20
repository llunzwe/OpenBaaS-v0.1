package domain

import "time"

// HsmKeyMetadata represents metadata for an HSM-backed key.
type HsmKeyMetadata struct {
	id              string
	tenantID        string
	keyType         string
	hsmSerial       string
	hsmSlot         int32
	keyLabel        string
	publicKeyHash   []byte
	vaultPath       string
	thresholdShares int32
	totalShares     int32
	activatedAt     *time.Time
	lastRotatedAt   *time.Time
}

func (k *HsmKeyMetadata) ID() string              { return k.id }
func (k *HsmKeyMetadata) TenantID() string        { return k.tenantID }
func (k *HsmKeyMetadata) KeyType() string         { return k.keyType }
func (k *HsmKeyMetadata) HsmSerial() string       { return k.hsmSerial }
func (k *HsmKeyMetadata) HsmSlot() int32          { return k.hsmSlot }
func (k *HsmKeyMetadata) KeyLabel() string        { return k.keyLabel }
func (k *HsmKeyMetadata) PublicKeyHash() []byte   { return k.publicKeyHash }
func (k *HsmKeyMetadata) VaultPath() string       { return k.vaultPath }
func (k *HsmKeyMetadata) ThresholdShares() int32  { return k.thresholdShares }
func (k *HsmKeyMetadata) TotalShares() int32      { return k.totalShares }
func (k *HsmKeyMetadata) ActivatedAt() *time.Time { return k.activatedAt }
func (k *HsmKeyMetadata) LastRotatedAt() *time.Time { return k.lastRotatedAt }

// ReconstructHsmKeyMetadata restores HSM key metadata from persistence.
func ReconstructHsmKeyMetadata(id, tenantID, keyType, hsmSerial string, hsmSlot int32, keyLabel string, publicKeyHash []byte, vaultPath string, thresholdShares, totalShares int32, activatedAt, lastRotatedAt *time.Time) *HsmKeyMetadata {
	return &HsmKeyMetadata{
		id:              id,
		tenantID:        tenantID,
		keyType:         keyType,
		hsmSerial:       hsmSerial,
		hsmSlot:         hsmSlot,
		keyLabel:        keyLabel,
		publicKeyHash:   publicKeyHash,
		vaultPath:       vaultPath,
		thresholdShares: thresholdShares,
		totalShares:     totalShares,
		activatedAt:     activatedAt,
		lastRotatedAt:   lastRotatedAt,
	}
}
