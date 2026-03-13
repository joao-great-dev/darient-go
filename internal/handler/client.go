package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/service"
)

type ClientHandler struct {
	svc *service.ClientService
}

func NewClientHandler(svc *service.ClientService) *ClientHandler {
	return &ClientHandler{svc: svc}
}

type createClientRequest struct {
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	BirthDate string `json:"birth_date"`
	Country   string `json:"country"`
}

type updateClientRequest struct {
	FullName  *string `json:"full_name"`
	Email     *string `json:"email"`
	BirthDate *string `json:"birth_date"`
	Country   *string `json:"country"`
}

func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid birth_date (use YYYY-MM-DD)")
		return
	}
	client, err := h.svc.Create(r.Context(), domain.CreateClientInput{
		FullName:  req.FullName,
		Email:     req.Email,
		BirthDate: birthDate,
		Country:   req.Country,
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, client)
}

func (h *ClientHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	client, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		Err(w, http.StatusNotFound, "client not found")
		return
	}
	JSON(w, http.StatusOK, client)
}

func (h *ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := limitOffset(r)
	list, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, list)
}

func (h *ClientHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req updateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	var birthDate *time.Time
	if req.BirthDate != nil {
		t, err := time.Parse("2006-01-02", *req.BirthDate)
		if err != nil {
			Err(w, http.StatusBadRequest, "invalid birth_date (use YYYY-MM-DD)")
			return
		}
		birthDate = &t
	}
	client, err := h.svc.Update(r.Context(), id, domain.UpdateClientInput{
		FullName:  req.FullName,
		Email:     req.Email,
		BirthDate: birthDate,
		Country:   req.Country,
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, client)
}

func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
