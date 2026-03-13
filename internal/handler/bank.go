package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/service"
)

type BankHandler struct {
	svc *service.BankService
}

func NewBankHandler(svc *service.BankService) *BankHandler {
	return &BankHandler{svc: svc}
}

type createBankRequest struct {
	Name string     `json:"name"`
	Type BankTypeReq `json:"type"`
}

type updateBankRequest struct {
	Name *string     `json:"name"`
	Type *BankTypeReq `json:"type"`
}

type BankTypeReq string

func (b BankTypeReq) toDomain() domain.BankType {
	switch b {
	case "PRIVATE":
		return domain.BankTypePrivate
	case "GOVERNMENT":
		return domain.BankTypeGovernment
	default:
		return domain.BankTypePrivate
	}
}

func (h *BankHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createBankRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	bank, err := h.svc.Create(r.Context(), domain.CreateBankInput{
		Name: req.Name,
		Type: req.Type.toDomain(),
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, bank)
}

func (h *BankHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	bank, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		Err(w, http.StatusNotFound, "bank not found")
		return
	}
	JSON(w, http.StatusOK, bank)
}

func (h *BankHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := limitOffset(r)
	list, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, list)
}

func (h *BankHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req updateBankRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	var typ *domain.BankType
	if req.Type != nil {
		t := (*req.Type).toDomain()
		typ = &t
	}
	bank, err := h.svc.Update(r.Context(), id, domain.UpdateBankInput{
		Name: req.Name,
		Type: typ,
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, bank)
}

func (h *BankHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
