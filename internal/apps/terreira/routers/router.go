package routers

import (
	"net/http"
	"net/url"
	"strings"

	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/handlers"
	"massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
)

func sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.EqualFold(u.Host, r.Host) || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
				http.Error(w, "Origem inválida", http.StatusForbidden)
				return
			}
		}
		next(w, r)
	}
}

// RegisterRoutes migrates the isolated schema before making routes available.
func RegisterRoutes(mux *http.ServeMux, db *gorm.DB) error {
	s := services.Service{DB: db}
	if err := s.Migrate(); err != nil {
		return err
	}
	h := handlers.Handler{Service: s}
	mux.HandleFunc("GET /terreira/api/admin/houses", auth.RequireAdmin(h.AdminHouses))
	mux.HandleFunc("GET /terreira/api/houses", auth.RequireAppAccess(auth.AppTerreira, h.Houses))
	mux.HandleFunc("POST /terreira/api/houses", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.Houses)))
	for _, method := range []string{"GET", "POST"} {
		mux.HandleFunc(method+" /terreira/api/houses/{houseID}/lines", auth.RequireAppAccess(auth.AppTerreira, h.Lines))
		mux.HandleFunc(method+" /terreira/api/houses/{houseID}/events", auth.RequireAppAccess(auth.AppTerreira, h.Events))
	}
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerEdit)))
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}/lines/{id}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerEdit)))
	mux.HandleFunc("DELETE /terreira/api/houses/{houseID}/lines/{id}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.DeleteLine)))
	mux.HandleFunc("GET /terreira/api/houses/{houseID}/lines/{id}/members", auth.RequireAppAccess(auth.AppTerreira, h.LineMembers))
	for _, method := range []string{"PUT", "DELETE"} {
		mux.HandleFunc(method+" /terreira/api/houses/{houseID}/lines/{id}/members/{memberID}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.LineMembers)))
	}
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}/events/{id}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerEdit)))
	mux.HandleFunc("GET /terreira/api/houses/{houseID}/members", auth.RequireAppAccess(auth.AppTerreira, h.OwnerMembers))
	mux.HandleFunc("GET /terreira/api/houses/{houseID}/members/{memberID}/lines/{lineID}", auth.RequireAppAccess(auth.AppTerreira, h.OwnerMemberLine))
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}/members/{memberID}/lines/{lineID}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerMemberLine)))
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}/members/{id}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerEdit)))
	mux.HandleFunc("GET /terreira/api/houses/{houseID}/members/{id}/obligations", auth.RequireAppAccess(auth.AppTerreira, h.OwnerObligations))
	mux.HandleFunc("PUT /terreira/api/houses/{houseID}/members/{id}/obligations/{obligationID}", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.OwnerEdit)))
	mux.HandleFunc("POST /terreira/api/houses/{houseID}/code", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.HouseCode)))
	mux.HandleFunc("POST /terreira/api/houses/{houseID}/members", sameOrigin(auth.RequireAppAccess(auth.AppTerreira, h.CreateMember)))
	mux.HandleFunc("POST /terreira/api/member/login", sameOrigin(h.MemberLogin))
	mux.HandleFunc("POST /terreira/api/member/logout", sameOrigin(h.MemberLogout))
	mux.HandleFunc("POST /terreira/api/member/password", sameOrigin(h.MemberChangePassword))
	mux.HandleFunc("GET /terreira/api/member/profile", h.MemberProfile)
	mux.HandleFunc("PUT /terreira/api/member/profile", sameOrigin(h.MemberProfile))
	mux.HandleFunc("GET /terreira/api/member/house", h.MemberHouse)
	mux.HandleFunc("GET /terreira/api/member/events", h.MemberEvents)
	mux.HandleFunc("GET /terreira/api/member/lines", h.MemberLines)
	mux.HandleFunc("GET /terreira/api/member/lines/{lineID}", h.MemberLine)
	mux.HandleFunc("PUT /terreira/api/member/lines/{lineID}", sameOrigin(h.MemberLine))
	mux.HandleFunc("GET /terreira/api/member/obligations", h.MemberObligations)
	mux.HandleFunc("POST /terreira/api/member/obligations", sameOrigin(h.MemberObligations))
	mux.HandleFunc("PUT /terreira/api/member/obligations/{id}", sameOrigin(h.MemberObligations))
	return nil
}
