package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/decode"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
)

type Handler struct{ Service services.Service }

func respond(w http.ResponseWriter, value any, err error, created bool) {
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrInvalid) {
			status = http.StatusBadRequest
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusNotFound
		}
		if errors.Is(err, services.ErrLineHasEvents) {
			status = http.StatusConflict
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if created {
		w.WriteHeader(http.StatusCreated)
	}
	_ = json.NewEncoder(w).Encode(value)
}

func (h Handler) Houses(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Não autenticado", 401)
		return
	}
	if r.Method == http.MethodGet {
		v, err := h.Service.Houses(u.Email)
		respond(w, v, err, false)
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	v, err := h.Service.CreateHouse(u.Email, input.Name)
	respond(w, v, err, true)
}

func (h Handler) Lines(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Não autenticado", 401)
		return
	}
	id, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	if r.Method == http.MethodGet {
		v, err := h.Service.Lines(u.Email, id)
		respond(w, v, err, false)
		return
	}
	var input struct {
		Name    string `json:"name"`
		SubName string `json:"sub_name"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	v, err := h.Service.CreateLine(u.Email, id, input.Name, input.SubName)
	respond(w, v, err, true)
}

func (h Handler) Events(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Não autenticado", 401)
		return
	}
	id, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	if r.Method == http.MethodGet {
		v, err := h.Service.Events(u.Email, id)
		respond(w, v, err, false)
		return
	}
	var input struct {
		LineID   uint      `json:"line_id"`
		Title    string    `json:"title"`
		StartsAt time.Time `json:"starts_at"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	v, err := h.Service.CreateEvent(u.Email, id, models.Event{LineID: input.LineID, Title: input.Title, StartsAt: input.StartsAt})
	respond(w, v, err, true)
}
