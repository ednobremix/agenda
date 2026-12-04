package handlers

import (
	"errors"
	"net"
	"net/http"
	"strconv"

	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/decode"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
)

const memberCookie = "terreira_member_session"

func secureMemberCookie(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(remote)
	return r.TLS != nil || host != "localhost" || err != nil || ip == nil || !ip.IsLoopback()
}

func (h Handler) HouseCode(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	house, err := h.Service.OwnerHouseCode(u.Email, id)
	respond(w, house, err, false)
}

func (h Handler) CreateMember(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id, err := decode.HouseID(r)
	if err != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	var input struct {
		Name     string  `json:"name"`
		Password *string `json:"password"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	var m models.Member
	if input.Password == nil {
		m, err = h.Service.PreregisterMember(u.Email, id, input.Name)
	} else {
		m, err = h.Service.CreateMember(u.Email, id, input.Name, *input.Password)
	}
	respond(w, m, err, true)
}

func (h Handler) MemberLogin(w http.ResponseWriter, r *http.Request) {
	var input struct {
		HouseCode  string `json:"house_code"`
		MemberCode string `json:"member_code"`
		Password   string `json:"password"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	token, err := h.Service.Login(input.HouseCode, input.MemberCode, input.Password)
	if errors.Is(err, services.ErrCredentials) {
		http.Error(w, "Credenciais inválidas", 401)
		return
	}
	if err != nil {
		respond(w, nil, err, false)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: memberCookie, Value: token, Path: "/terreira/api/member", HttpOnly: true, Secure: secureMemberCookie(r), SameSite: http.SameSiteStrictMode, MaxAge: 43200})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) member(w http.ResponseWriter, r *http.Request) (models.Member, bool) {
	cookie, err := r.Cookie(memberCookie)
	if err == nil {
		m, e := h.Service.SessionMember(cookie.Value)
		if e == nil {
			return m, true
		}
		if !errors.Is(e, gorm.ErrRecordNotFound) && !errors.Is(e, services.ErrCredentials) {
			respond(w, nil, e, false)
			return models.Member{}, false
		}
	}
	http.Error(w, "Não autenticado", 401)
	return models.Member{}, false
}

func (h Handler) MemberLogout(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.member(w, r); !ok {
		return
	}
	c, _ := r.Cookie(memberCookie)
	if err := h.Service.Logout(c.Value); err != nil {
		respond(w, nil, err, false)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: memberCookie, Path: "/terreira/api/member", HttpOnly: true, Secure: secureMemberCookie(r), SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) MemberProfile(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		respond(w, m, nil, false)
		return
	}
	var input struct {
		Name      string  `json:"name"`
		Address   *string `json:"address"`
		Phone     *string `json:"phone"`
		BirthDate *string `json:"birth_date"`
		CPF       *string `json:"cpf"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	address, phone, birthDate, cpf := m.Address, m.Phone, m.BirthDate, m.CPF
	if input.Address != nil {
		address = *input.Address
	}
	if input.Phone != nil {
		phone = *input.Phone
	}
	if input.BirthDate != nil {
		birthDate = *input.BirthDate
	}
	if input.CPF != nil {
		cpf = *input.CPF
	}
	m, err := h.Service.UpdateMemberProfile(m, input.Name, address, phone, birthDate, cpf)
	respond(w, m, err, false)
}

func (h Handler) MemberChangePassword(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	var input struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	cookie, err := r.Cookie(memberCookie)
	if err != nil {
		http.Error(w, "Não autenticado", 401)
		return
	}
	if err := h.Service.ChangeMemberPassword(m, input.CurrentPassword, input.NewPassword, cookie.Value); err != nil {
		if errors.Is(err, services.ErrCredentials) {
			http.Error(w, "Senha atual inválida", 401)
			return
		}
		respond(w, nil, err, false)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) MemberHouse(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	var house models.House
	err := h.Service.DB.First(&house, m.HouseID).Error
	respond(w, house, err, false)
}

func (h Handler) MemberEvents(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	items, err := h.Service.MemberEvents(m)
	respond(w, items, err, false)
}

func (h Handler) MemberObligations(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		items, err := h.Service.Obligations(m)
		respond(w, items, err, false)
		return
	}
	var input struct {
		LineID       *uint   `json:"line_id"`
		Type         *string `json:"type"`
		Date         *string `json:"date"`
		Observations *string `json:"observations"`
		Description  *string `json:"description"`
	}
	if decode.Body(w, r, &input) != nil {
		http.Error(w, "Dados inválidos", 400)
		return
	}
	var id uint64
	if r.Method == http.MethodPut {
		var err error
		id, err = strconv.ParseUint(r.PathValue("id"), 10, 32)
		if err != nil || id == 0 {
			http.Error(w, "ID inválido", 400)
			return
		}
	}
	if input.LineID == nil && input.Type == nil && input.Date == nil && input.Observations == nil {
		if input.Description == nil {
			http.Error(w, "Dados inválidos", 400)
			return
		}
		o, err := h.Service.SaveObligation(m, uint(id), *input.Description)
		respond(w, o, err, id == 0)
		return
	}
	observations := ""
	if input.Observations != nil {
		observations = *input.Observations
	} else if input.Description != nil {
		observations = *input.Description
	}
	var lineID uint
	var kind, date string
	if input.LineID != nil {
		lineID = *input.LineID
	}
	if input.Type != nil {
		kind = *input.Type
	}
	if input.Date != nil {
		date = *input.Date
	}
	o, err := h.Service.SaveMemberObligation(m, uint(id), lineID, kind, date, observations)
	respond(w, o, err, id == 0)
}
