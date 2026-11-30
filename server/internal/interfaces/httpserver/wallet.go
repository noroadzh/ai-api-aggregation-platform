package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
)

func (s *Server) SetWallet(w *wallet.Store) { s.Wallet = w }

func (s *Server) mountWallet() {
	s.Mux.HandleFunc("GET /api/admin/redeem-codes", s.withSession(entity.RoleAdmin, s.handleListRedeemCodes))
	s.Mux.HandleFunc("POST /api/admin/redeem-codes", s.withSession(entity.RoleAdmin, s.handleCreateRedeemCodes))
	s.Mux.HandleFunc("POST /api/admin/users/{id}/adjust", s.withSession(entity.RoleAdmin, s.handleAdjustBalance))
	s.Mux.HandleFunc("POST /api/tenant/wallet/redeem", s.withSession(entity.RoleUser, s.handleRedeem))
	s.Mux.HandleFunc("GET /api/admin/wallet/ledger", s.withSession(entity.RoleAdmin, s.handleWalletLedger))
}

func (s *Server) handleListRedeemCodes(w http.ResponseWriter, _ *http.Request) {
	if s.Wallet == nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	writeJSON(w, http.StatusOK, s.Wallet.List())
}

func (s *Server) handleCreateRedeemCodes(w http.ResponseWriter, r *http.Request) {
	if s.Wallet == nil {
		writeErr(w, http.StatusServiceUnavailable, "wallet_disabled", "wallet unavailable")
		return
	}
	var body struct {
		AmountMicro int64  `json:"amount_micro"`
		Currency    string `json:"currency"`
		Note        string `json:"note"`
		Count       int    `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	codes, err := s.Wallet.Create(body.AmountMicro, body.Currency, body.Note, body.Count)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "wallet.code.create", codes[0].Code, "")
	writeJSON(w, http.StatusCreated, codes)
}

func (s *Server) handleRedeem(w http.ResponseWriter, r *http.Request) {
	if s.Wallet == nil || s.Ctrl == nil || s.Ctrl.Users == nil {
		writeErr(w, http.StatusServiceUnavailable, "wallet_disabled", "wallet unavailable")
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	sess := sessionFrom(r.Context())
	code, err := s.Wallet.Redeem(body.Code, sess.Username)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_code", "invalid or used code")
		return
	}
	u, err := s.Ctrl.Users.CreditUser(sess.Username, code.AmountMicro)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "credit_failed", err.Error())
		return
	}
	s.Wallet.AppendLedger(wallet.LedgerEntry{
		TenantID: u.TenantID, UserID: u.ID, Kind: "redeem",
		DeltaMicro: code.AmountMicro, BalanceAfter: u.BalanceMicro, Ref: code.Code,
	})
	s.audit(sess.Username, "wallet.redeem", code.Code, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "credited_micro": code.AmountMicro})
}

func (s *Server) handleAdjustBalance(w http.ResponseWriter, r *http.Request) {
	if s.Ctrl == nil || s.Ctrl.Users == nil {
		writeErr(w, http.StatusServiceUnavailable, "users_disabled", "users unavailable")
		return
	}
	id := r.PathValue("id")
	var body struct {
		DeltaMicro int64  `json:"delta_micro"`
		Note       string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.DeltaMicro == 0 {
		writeErr(w, http.StatusBadRequest, "invalid_request", "delta_micro required")
		return
	}
	u, err := s.Ctrl.Users.AdjustBalance(id, body.DeltaMicro)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "user not found")
		return
	}
	if s.Wallet != nil {
		s.Wallet.AppendLedger(wallet.LedgerEntry{
			TenantID: u.TenantID, UserID: u.ID, Kind: "adjust",
			DeltaMicro: body.DeltaMicro, BalanceAfter: u.BalanceMicro, Ref: body.Note,
		})
	}
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "wallet.adjust", id, body.Note)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleWalletLedger(w http.ResponseWriter, _ *http.Request) {
	if s.Wallet == nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	writeJSON(w, http.StatusOK, s.Wallet.ListLedger(100))
}
