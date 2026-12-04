package handlers

import (
	"net/http"

	"massage-scheduler/internal/apps/terreira/decode"
	"massage-scheduler/internal/common/auth"
)

func (h Handler) LineMembers(w http.ResponseWriter, r *http.Request) {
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
	if r.Method == http.MethodGet {
		items, err := h.Service.LineMembers(u.Email, houseID, lineID)
		respond(w, items, err, false)
		return
	}
	memberID, err := pathID(r, "memberID")
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := h.Service.SetLineMember(u.Email, houseID, lineID, memberID, r.Method == http.MethodPut); err != nil {
		respond(w, nil, err, false)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
