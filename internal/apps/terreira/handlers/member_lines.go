package handlers

import (
	"net/http"

	"massage-scheduler/internal/apps/terreira/decode"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/common/auth"
)

func lineData(w http.ResponseWriter, r *http.Request) (*models.LineData, bool) {
	if r.Method == http.MethodGet {
		return nil, true
	}
	var input struct {
		Guia1            *string `json:"guia1"`
		Guia2            *string `json:"guia2"`
		Cabeca           *string `json:"cabeca"`
		Corpo            *string `json:"corpo"`
		Passagem         *string `json:"passagem"`
		Bara             *string `json:"bara"`
		DataInicio       *string `json:"data_inicio"`
		MaePaiSanto      *string `json:"mae_pai_santo"`
		MadrinhaPadrinho *string `json:"madrinha_padrinho"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return nil, false
	}
	fields := []*string{input.Guia1, input.Guia2, input.Cabeca, input.Corpo, input.Passagem, input.Bara, input.DataInicio, input.MaePaiSanto, input.MadrinhaPadrinho}
	for _, field := range fields {
		if field == nil || len(*field) > 1000 {
			http.Error(w, "Dados inválidos", 400)
			return nil, false
		}
	}
	return &models.LineData{Guia1: *input.Guia1, Guia2: *input.Guia2, Cabeca: *input.Cabeca, Corpo: *input.Corpo, Passagem: *input.Passagem, Bara: *input.Bara, DataInicio: *input.DataInicio, MaePaiSanto: *input.MaePaiSanto, MadrinhaPadrinho: *input.MadrinhaPadrinho}, true
}

func (h Handler) OwnerMemberLine(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	houseID, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	memberID, err := pathID(r, "memberID")
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	lineID, err := pathID(r, "lineID")
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	data, ok := lineData(w, r)
	if !ok {
		return
	}
	item, err := h.Service.OwnerMemberLine(u.Email, houseID, memberID, lineID, data)
	respond(w, item, err, false)
}

func (h Handler) MemberLines(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	items, err := h.Service.MemberLines(m.HouseID, m.ID)
	respond(w, items, err, false)
}

func (h Handler) MemberLine(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	lineID, err := pathID(r, "lineID")
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	data, ok := lineData(w, r)
	if !ok {
		return
	}
	item, err := h.Service.MemberLine(m.HouseID, m.ID, lineID, data)
	respond(w, item, err, false)
}
