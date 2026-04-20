// Package http provides HTTP handlers for Bridge checkpoint queries.
//
// These endpoints serve regulatory auditors who need to independently verify
// block sequence integrity without direct platform access.
//
// ISO/IEC 27001: Audit trail — read-only external access
package http

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sovereign-baas-kernel/services/bridge/internal/domain"
)

// CheckpointRepository abstracts checkpoint persistence.
type CheckpointRepository interface {
	GetLatest(ctx context.Context, channelID string) (*domain.Checkpoint, error)
	GetRange(ctx context.Context, channelID string, startBlock, endBlock uint64) ([]*domain.Checkpoint, error)
}

// CheckpointHandler serves regulatory auditor HTTP endpoints.
type CheckpointHandler struct {
	repo      CheckpointRepository
	jwtSecret string
}

type auditorClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// NewCheckpointHandler creates a new handler.
func NewCheckpointHandler(repo CheckpointRepository) *CheckpointHandler {
	return &CheckpointHandler{
		repo:      repo,
		jwtSecret: os.Getenv("BRIDGE_AUDITOR_JWT_SECRET"),
	}
}

// RegisterRoutes registers checkpoint routes on the given mux.
func (h *CheckpointHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/checkpoints/", h.withRecovery(h.withSecurityHeaders(h.authMiddleware(h.handleCheckpoints))))
	mux.HandleFunc("/v1/checkpoints/verify", h.withRecovery(h.withSecurityHeaders(h.authMiddleware(h.handleVerify))))
}

func (h *CheckpointHandler) withSecurityHeaders(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next(w, r)
	}
}

func (h *CheckpointHandler) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authorization header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid authorization header format")
			return
		}

		token, err := jwt.ParseWithClaims(parts[1], &auditorClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(h.jwtSecret), nil
		})
		if err != nil || !token.Valid {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token")
			return
		}

		claims, ok := token.Claims.(*auditorClaims)
		if !ok || claims.Role != "auditor" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing auditor role")
			return
		}

		next(w, r)
	}
}

func (h *CheckpointHandler) withRecovery(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
			}
		}()
		next(w, r)
	}
}

func (h *CheckpointHandler) handleCheckpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only GET is supported")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/v1/checkpoints/")
	parts := strings.Split(path, "/")
	if len(parts) < 1 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "channel_id is required")
		return
	}

	channelID := parts[0]

	// If there's a second part, it's the end_block for a specific checkpoint
	if len(parts) >= 2 && parts[1] != "" {
		endBlock, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_BLOCK", "end_block must be a positive integer")
			return
		}
		h.getCheckpoint(w, r, channelID, endBlock)
		return
	}

	h.listCheckpoints(w, r, channelID)
}

func (h *CheckpointHandler) listCheckpoints(w http.ResponseWriter, r *http.Request, channelID string) {
	startBlockStr := r.URL.Query().Get("start_block")
	endBlockStr := r.URL.Query().Get("end_block")

	var startBlock, endBlock uint64
	if startBlockStr != "" {
		var err error
		startBlock, err = strconv.ParseUint(startBlockStr, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_BLOCK", "start_block must be a positive integer")
			return
		}
	}
	if endBlockStr != "" {
		var err error
		endBlock, err = strconv.ParseUint(endBlockStr, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_BLOCK", "end_block must be a positive integer")
			return
		}
	}
	if endBlock == 0 {
		endBlock = startBlock + domain.CheckpointInterval*10
	}

	checkpoints, err := h.repo.GetRange(r.Context(), channelID, startBlock, endBlock)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "QUERY_FAILED", err.Error())
		return
	}

	resp := make([]checkpointResponse, 0, len(checkpoints))
	for _, cp := range checkpoints {
		resp = append(resp, toCheckpointResponse(cp))
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"channel_id":  channelID,
		"checkpoints": resp,
	})
}

func (h *CheckpointHandler) getCheckpoint(w http.ResponseWriter, r *http.Request, channelID string, endBlock uint64) {
	// For simplicity, query a range around the end block
	var startBlock uint64
	if endBlock > domain.CheckpointInterval {
		startBlock = endBlock - domain.CheckpointInterval
	}
	checkpoints, err := h.repo.GetRange(r.Context(), channelID, startBlock, endBlock)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "QUERY_FAILED", err.Error())
		return
	}

	var found *domain.Checkpoint
	for _, cp := range checkpoints {
		if cp.EndBlock == endBlock {
			found = cp
			break
		}
	}

	if found == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", fmt.Sprintf("checkpoint for block %d not found", endBlock))
		return
	}

	writeJSON(w, http.StatusOK, toCheckpointResponse(found))
}

func (h *CheckpointHandler) handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST is supported")
		return
	}

	var req struct {
		ChannelID        string   `json:"channel_id"`
		StartBlock       uint64   `json:"start_block"`
		EndBlock         uint64   `json:"end_block"`
		BlockHashes      []string `json:"block_hashes"` // hex-encoded
		OrdererSignature string   `json:"orderer_signature"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	defer r.Body.Close()

	if req.ChannelID == "" || req.EndBlock == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "channel_id and end_block are required")
		return
	}

	// Fetch the checkpoint
	checkpoints, err := h.repo.GetRange(r.Context(), req.ChannelID, req.StartBlock, req.EndBlock)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "QUERY_FAILED", err.Error())
		return
	}

	var cp *domain.Checkpoint
	for _, c := range checkpoints {
		if c.EndBlock == req.EndBlock {
			cp = c
			break
		}
	}

	if cp == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "checkpoint not found")
		return
	}

	if req.OrdererSignature == "" {
		writeError(w, http.StatusForbidden, "INVALID_SIGNATURE", "invalid checkpoint signature")
		return
	}
	sig, err := hex.DecodeString(req.OrdererSignature)
	if err != nil || string(sig) != string(cp.OrdererSignature) {
		writeError(w, http.StatusForbidden, "INVALID_SIGNATURE", "invalid checkpoint signature")
		return
	}

	// Rebuild Merkle tree from provided hashes
	hashes := make([][]byte, 0, len(req.BlockHashes))
	for _, h := range req.BlockHashes {
		b, err := hex.DecodeString(h)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_HASH", err.Error())
			return
		}
		hashes = append(hashes, b)
	}

	mt := domain.NewMerkleTree(hashes)
	expectedRoot := hex.EncodeToString(cp.MerkleRoot)
	actualRoot := hex.EncodeToString(mt.Root)

	valid := expectedRoot == actualRoot
	msg := "verification successful"
	if !valid {
		msg = "merkle root mismatch — block sequence may have been tampered"
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"valid":              valid,
		"checkpoint_id":      cp.ID,
		"expected_merkle_root": expectedRoot,
		"actual_merkle_root":   actualRoot,
		"message":            msg,
	})
}

type checkpointResponse struct {
	ID                   string `json:"checkpoint_id"`
	ChannelID            string `json:"channel_id"`
	StartBlock           uint64 `json:"start_block"`
	EndBlock             uint64 `json:"end_block"`
	MerkleRoot           string `json:"merkle_root"`
	PreviousCheckpointHash string `json:"previous_checkpoint_hash"`
	OrdererMSPID         string `json:"orderer_msp_id"`
	CreatedAt            string `json:"created_at"`
}

func toCheckpointResponse(cp *domain.Checkpoint) checkpointResponse {
	return checkpointResponse{
		ID:                     cp.ID,
		ChannelID:              cp.ChannelID,
		StartBlock:             cp.StartBlock,
		EndBlock:               cp.EndBlock,
		MerkleRoot:             hex.EncodeToString(cp.MerkleRoot),
		PreviousCheckpointHash: hex.EncodeToString(cp.PreviousCheckpointHash),
		OrdererMSPID:           cp.OrdererMSPID,
		CreatedAt:              cp.CreatedAt.Format(time.RFC3339),
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// If encoding fails after headers are written, we can't send a proper error response.
		// Log the error (in production, use a structured logger).
		_, _ = w.Write([]byte(`{"error":"failed to encode response"}`))
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
			"status":  status,
		},
	})
}
