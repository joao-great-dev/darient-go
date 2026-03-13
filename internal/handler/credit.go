package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/service"
)

type CreditHandler struct {
	svc *service.CreditService
}

func NewCreditHandler(svc *service.CreditService) *CreditHandler {
	return &CreditHandler{svc: svc}
}

type createCreditRequest struct {
	ClientID   string       `json:"client_id"`
	BankID     string       `json:"bank_id"`
	MinPayment float64      `json:"min_payment"`
	MaxPayment float64      `json:"max_payment"`
	TermMonths int          `json:"term_months"`
	CreditType CreditTypeReq `json:"credit_type"`
}

type updateCreditStatusRequest struct {
	Status CreditStatusReq `json:"status"`
}

type CreditTypeReq string
type CreditStatusReq string

func (c CreditTypeReq) toDomain() domain.CreditType {
	switch c {
	case "AUTO":
		return domain.CreditTypeAuto
	case "MORTGAGE":
		return domain.CreditTypeMortgage
	case "COMMERCIAL":
		return domain.CreditTypeCommercial
	default:
		return domain.CreditTypeCommercial
	}
}

func (c CreditStatusReq) toDomain() domain.CreditStatus {
	switch c {
	case "PENDING":
		return domain.CreditStatusPending
	case "APPROVED":
		return domain.CreditStatusApproved
	case "REJECTED":
		return domain.CreditStatusRejected
	default:
		return domain.CreditStatusPending
	}
}

func (h *CreditHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid client_id")
		return
	}
	bankID, err := uuid.Parse(req.BankID)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid bank_id")
		return
	}
	credit, err := h.svc.Create(r.Context(), domain.CreateCreditInput{
		ClientID:   clientID,
		BankID:     bankID,
		MinPayment: req.MinPayment,
		MaxPayment: req.MaxPayment,
		TermMonths: req.TermMonths,
		CreditType: req.CreditType.toDomain(),
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, credit)
}

func (h *CreditHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	credit, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		Err(w, http.StatusNotFound, "credit not found")
		return
	}
	JSON(w, http.StatusOK, credit)
}

func (h *CreditHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := limitOffset(r)
	list, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, list)
}

func (h *CreditHandler) ListByClientID(w http.ResponseWriter, r *http.Request) {
	clientIDStr := chi.URLParam(r, "clientId")
	clientID, err := uuid.Parse(clientIDStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid client_id")
		return
	}
	limit, offset := limitOffset(r)
	list, err := h.svc.ListByClientID(r.Context(), clientID, limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, list)
}

func (h *CreditHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req updateCreditStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	credit, err := h.svc.UpdateStatus(r.Context(), id, req.Status.toDomain())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, credit)
}

func (h *CreditHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
