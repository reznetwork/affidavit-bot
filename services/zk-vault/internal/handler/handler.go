package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/affidavit/zk-vault/internal/vault"
)

type Handler struct {
	v *vault.Vault
}

func New(v *vault.Vault) *Handler {
	return &Handler{v: v}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/health":
		h.health(w, r)
	case "/v1/store":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.store(w, r)
	case "/v1/anchor":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.anchor(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type StoreRequest struct {
	TenantID    string `json:"tenant_id"`
	ChatID      string `json:"chat_id"`
	MessageID   int64  `json:"message_id"`
	Timestamp   int64  `json:"timestamp"`
	ContentHash string `json:"content_hash"`
	BlobRef     string `json:"blob_ref"`
}

func (h *Handler) store(w http.ResponseWriter, r *http.Request) {
	var req StoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.TenantID == "" || req.ChatID == "" || req.ContentHash == "" || req.BlobRef == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	err := h.v.StoreMessage(r.Context(), req.TenantID, req.ChatID, req.MessageID, req.Timestamp, req.ContentHash, req.BlobRef)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "stored"})
}

type AnchorRequest struct {
	TenantID string `json:"tenant_id"`
	ChatID   string `json:"chat_id"`
}

func (h *Handler) anchor(w http.ResponseWriter, r *http.Request) {
	var req AnchorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.TenantID == "" || req.ChatID == "" {
		http.Error(w, "missing tenant_id or chat_id", http.StatusBadRequest)
		return
	}

	// TODO: wire real AnchorClient (EVM)
	root, txHash, err := h.v.BuildAndAnchor(r.Context(), req.TenantID, req.ChatID, &noopAnchor{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"root_hash": root,
		"tx_hash":   txHash,
	})
}

type noopAnchor struct{}

func (n *noopAnchor) Anchor(ctx context.Context, tenantID, chatID, merkleRoot string) (string, error) {
	if len(merkleRoot) > 62 {
		return "0x" + merkleRoot[:62], nil
	}
	return "0x" + merkleRoot, nil
}
