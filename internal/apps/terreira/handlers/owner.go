package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"massage-scheduler/internal/apps/terreira/decode"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
)

func pathID(r *http.Request, key string) (uint, error) {
	id, err := strconv.ParseUint(r.PathValue(key), 10, 32)
	if err != nil || id == 0 {
		return 0, strconv.ErrSyntax
	}
	return uint(id), nil
}

func (h Handler) OwnerMembers(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	items, err := h.Service.OwnerMembers(u.Email, id)
	respond(w, items, err, false)
}

func (h Handler) DeleteLine(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	houseID, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	lineID, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := h.Service.DeleteLine(u.Email, houseID, lineID); err != nil {
		respond(w, nil, err, false)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) OwnerObligations(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	houseID, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	items, err := h.Service.OwnerObligations(u.Email, houseID, id)
	respond(w, items, err, false)
}

func (h Handler) OwnerEdit(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	houseID, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	kind := "house"
	if strings.Contains(r.Pattern, "/lines/") {
		kind = "line"
	} else if strings.Contains(r.Pattern, "/events/") {
		kind = "event"
	} else if strings.Contains(r.Pattern, "/obligations/") {
		kind = "obligation"
	} else if strings.Contains(r.Pattern, "/members/") {
		kind = "member"
	}
	var id, obligationID uint
	if kind != "house" {
		id, err = pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", 400)
			return
		}
	}
	if kind == "obligation" {
		obligationID, err = pathID(r, "obligationID")
		if err != nil {
			http.Error(w, "ID inválido", 400)
			return
		}
	}
	var name, password string
	var address, subName *string
	var event models.Event
	var obligation *models.Obligation
	switch kind {
	case "house":
		var input struct {
			Name    string  `json:"name"`
			Address *string `json:"address"`
		}
		err = decode.Body(w, r, &input)
		name, address = input.Name, input.Address
	case "line":
		var input struct {
			Name    string  `json:"name"`
			SubName *string `json:"sub_name"`
		}
		err = decode.Body(w, r, &input)
		name, subName = input.Name, input.SubName
	case "member":
		var input struct {
			Name     string `json:"name"`
			Password string `json:"password"`
		}
		err = decode.Body(w, r, &input)
		name, password = input.Name, input.Password
	case "obligation":
		var input struct {
			LineID       *uint   `json:"line_id"`
			Type         *string `json:"type"`
			Date         *string `json:"date"`
			Observations *string `json:"observations"`
			Description  *string `json:"description"`
		}
		err = decode.Body(w, r, &input)
		if input.LineID != nil || input.Type != nil || input.Date != nil || input.Observations != nil {
			obligation = &models.Obligation{ID: obligationID}
			if input.LineID != nil {
				obligation.LineID = *input.LineID
			}
			if input.Type != nil {
				obligation.Type = *input.Type
			}
			if input.Date != nil {
				obligation.Date = *input.Date
			}
			if input.Observations != nil {
				obligation.Description = *input.Observations
			} else if input.Description != nil {
				obligation.Description = *input.Description
			}
		} else if input.Description != nil {
			name = *input.Description
		} else {
			err = services.ErrInvalid
		}
	case "event":
		var input struct {
			LineID   uint      `json:"line_id"`
			Title    string    `json:"title"`
			StartsAt time.Time `json:"starts_at"`
		}
		err = decode.Body(w, r, &input)
		event = models.Event{LineID: input.LineID, Title: input.Title, StartsAt: input.StartsAt}
	}
	if err != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	if obligation != nil {
		item, err := h.Service.OwnerSaveObligation(u.Email, houseID, id, *obligation)
		respond(w, item, err, false)
		return
	}
	item, err := h.Service.OwnerEdit(u.Email, houseID, id, obligationID, kind, name, password, event, address, subName)
	respond(w, item, err, false)
}
