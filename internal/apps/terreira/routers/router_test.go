package routers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	commonadmin "massage-scheduler/internal/common/admin"
	"massage-scheduler/internal/common/auth"
	common "massage-scheduler/internal/common/models"
)

func TestPrivateHouseRoutes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	old := common.GORM
	common.GORM = db
	defer func() { common.GORM = old }()
	if err := db.AutoMigrate(&common.User{}); err != nil {
		t.Fatal(err)
	}
	for i, email := range []string{"owner@example.com", "other@example.com"} {
		if err := db.Create(&common.User{Email: email, Username: fmt.Sprint("user", i), GoogleID: fmt.Sprint("google", i), HasTerreira: true}).Error; err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	if err := RegisterRoutes(mux, db); err != nil {
		t.Fatal(err)
	}
	cookie := func(email string) *http.Cookie {
		w := httptest.NewRecorder()
		if err := auth.SetSessionCookie(w, httptest.NewRequest("GET", "/", nil), email, "user"); err != nil {
			t.Fatal(err)
		}
		return w.Result().Cookies()[0]
	}
	owner, other := cookie("owner@example.com"), cookie("other@example.com")
	request := func(method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("got %d, want %d: %s", w.Code, status, w.Body.String())
		}
	}
	base := "/terreira/api/houses"
	check(request("GET", base, "", nil), 401)
	allowed := false
	if err := commonadmin.UpdateUserAccess("owner@example.com", false, false, false, &allowed); err != nil {
		t.Fatal(err)
	}
	check(request("GET", base, "", owner), 403)
	check(request("POST", base, `{"name":"Casa"}`, owner), 403)
	allowed = true
	if err := commonadmin.UpdateUserAccess("owner@example.com", false, false, false, &allowed); err != nil {
		t.Fatal(err)
	}
	check(request("GET", base, "", owner), 200)
	if err := commonadmin.UpdateUserAccess("owner@example.com", false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	check(request("GET", base, "", owner), 200)
	check(request("POST", base, `{"name":"Casa"}`, nil), 401)
	check(request("POST", base, `{"name":"  "}`, owner), 400)
	w := request("POST", base, `{"name":"Casa"}`, owner)
	check(w, 201)
	var house models.House
	if err := json.Unmarshal(w.Body.Bytes(), &house); err != nil {
		t.Fatal(err)
	}
	if house.Code == nil || *house.Code == "" {
		t.Fatal("código da casa não gerado")
	}
	path := fmt.Sprintf("%s/%d", base, house.ID)
	memberCreate := path + "/members"
	check(request("POST", memberCreate, `{"name":"Pré"}`, nil), 401)
	check(request("POST", memberCreate, `{"name":"Pré"}`, other), 404)
	check(request("POST", memberCreate, `{"name":"  "}`, owner), 400)
	w = request("POST", memberCreate, `{"name":" Pré "}`, owner)
	check(w, 201)
	var preregistered models.Member
	if err := json.Unmarshal(w.Body.Bytes(), &preregistered); err != nil {
		t.Fatal(err)
	}
	if preregistered.Code != fmt.Sprintf("%04d", preregistered.ID) || preregistered.Name != "Pré" || strings.Contains(w.Body.String(), "password") {
		t.Fatalf("cadastro inesperado: %s", w.Body.String())
	}
	loginBody, _ := json.Marshal(map[string]string{"house_code": *house.Code, "member_code": preregistered.Code, "password": *house.Code + "123"})
	check(request("POST", "/terreira/api/member/login", string(loginBody), nil), 204)
	loginBody, _ = json.Marshal(map[string]string{"house_code": *house.Code, "member_code": preregistered.Code, "password": "errada"})
	check(request("POST", "/terreira/api/member/login", string(loginBody), nil), 401)
	check(request("GET", path+"/lines", "", other), 404)
	check(request("POST", path+"/lines", `{"name":"Umbanda"}`, other), 404)
	w = request("POST", path+"/lines", `{"name":"Umbanda"}`, owner)
	check(w, 201)
	var line models.Line
	if err := json.Unmarshal(w.Body.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), `"sub_name":""`) {
		t.Fatal(w.Body.String())
	}
	w = request("POST", path+"/lines", `{"name":"Outra","sub_name":"  Caboclo  "}`, owner)
	check(w, 201)
	var second models.Line
	if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil || second.SubName != "Caboclo" {
		t.Fatalf("linha inesperada: %s (%v)", w.Body.String(), err)
	}
	secondPath := fmt.Sprintf("%s/lines/%d", path, second.ID)
	check(request("PUT", secondPath, `{"name":"Outra","sub_name":"Invasão"}`, other), 404)
	w = request("POST", base, `{"name":"Outra casa"}`, owner)
	check(w, 201)
	var otherHouse models.House
	if err := json.Unmarshal(w.Body.Bytes(), &otherHouse); err != nil {
		t.Fatal(err)
	}
	check(request("PUT", fmt.Sprintf("%s/%d/lines/%d", base, otherHouse.ID, second.ID), `{"name":"Outra","sub_name":"Invasão"}`, owner), 404)
	check(request("PUT", secondPath, `{"name":"Outra","sub_name":"`+strings.Repeat("x", 201)+`"}`, owner), 400)
	check(request("POST", path+"/lines", `{"name":"X","sub_name":"`+strings.Repeat("x", 201)+`"}`, owner), 400)
	check(request("POST", path+"/lines", `{"name":"X","sub_name":12}`, owner), 400)
	check(request("PUT", secondPath, `{"name":"Renomeada"}`, owner), 200)
	w = request("GET", path+"/lines", "", owner)
	check(w, 200)
	if !strings.Contains(w.Body.String(), `"sub_name":"Caboclo"`) {
		t.Fatal(w.Body.String())
	}
	check(request("PUT", secondPath, `{"name":"Renomeada","sub_name":"  Novo  "}`, owner), 200)
	var persisted models.Line
	if err := db.First(&persisted, second.ID).Error; err != nil || persisted.SubName != "Novo" {
		t.Fatalf("persistência inesperada: %+v (%v)", persisted, err)
	}
	check(request("PUT", secondPath, `{"name":"Renomeada","sub_name":""}`, owner), 200)
	if err := db.First(&persisted, second.ID).Error; err != nil || persisted.SubName != "" {
		t.Fatalf("limpeza inesperada: %+v (%v)", persisted, err)
	}
	check(request("POST", path+"/events", fmt.Sprintf(`{"line_id":%d,"title":"Gira","starts_at":"2027-01-02T10:00:00Z"}`, line.ID), owner), 201)
	check(request("PUT", path, `{"name":"Nova"}`, other), 404)
	check(request("PUT", path, `{"name":"Nova","address":" Rua Um, 10 "}`, owner), 200)
	w = request("GET", base, "", owner)
	check(w, 200)
	if !strings.Contains(w.Body.String(), `"address":"Rua Um, 10"`) {
		t.Fatal(w.Body.String())
	}
	check(request("PUT", path, `{"name":"Nova"}`, owner), 200)
	w = request("GET", base, "", owner)
	if !strings.Contains(w.Body.String(), `"address":"Rua Um, 10"`) {
		t.Fatal(w.Body.String())
	}
	check(request("PUT", path, `{"name":"Nova","address":"`+strings.Repeat("a", 501)+`"}`, owner), 400)
	check(request("PUT", path, `{"name":"Nova","address":""}`, owner), 200)
	w = request("GET", base, "", owner)
	if !strings.Contains(w.Body.String(), `"address":""`) {
		t.Fatal(w.Body.String())
	}
	linePath := fmt.Sprintf("%s/lines/%d", path, line.ID)
	check(request("PUT", linePath, `{"name":"Outra"}`, other), 404)
	check(request("PUT", linePath, `{"name":"Outra"}`, owner), 200)
	var event models.Event
	if err := db.Where("house_id = ?", house.ID).First(&event).Error; err != nil {
		t.Fatal(err)
	}
	eventPath := fmt.Sprintf("%s/events/%d", path, event.ID)
	eventBody := fmt.Sprintf(`{"line_id":%d,"title":"Mudou","starts_at":"2027-01-02T10:00:00Z"}`, line.ID)
	check(request("PUT", eventPath, eventBody, other), 404)
	check(request("PUT", eventPath, `{"line_id":999,"title":"X","starts_at":"2027-01-02T10:00:00Z"}`, owner), 404)
	check(request("PUT", eventPath, eventBody, owner), 200)
	s := services.Service{DB: db}
	m, err := s.CreateMember("owner@example.com", house.ID, "Membro", "password1")
	if err != nil {
		t.Fatal(err)
	}
	o, err := s.SaveObligation(m, 0, "Obrigação")
	if err != nil {
		t.Fatal(err)
	}
	memberPath := fmt.Sprintf("%s/members/%d", path, m.ID)
	obligationPath := fmt.Sprintf("%s/obligations/%d", memberPath, o.ID)
	check(request("GET", path+"/members", "", other), 404)
	check(request("GET", path+"/members", "", owner), 200)
	check(request("GET", memberPath+"/obligations", "", owner), 200)
	check(request("PUT", memberPath, `{"name":"Mudei"}`, other), 404)
	check(request("PUT", memberPath, `{"name":"Mudei"}`, owner), 200)
	check(request("PUT", obligationPath, `{"description":"Mudei"}`, other), 404)
	check(request("PUT", obligationPath, `{"description":"Mudei"}`, owner), 200)
	if err := s.SetLineMember("owner@example.com", house.ID, line.ID, m.ID, true); err != nil {
		t.Fatal(err)
	}
	check(request("PUT", obligationPath, fmt.Sprintf(`{"line_id":%d,"type":"Obrigação","date":"2027-01-02","observations":"Resguardo"}`, line.ID), owner), 200)
	var savedObligation models.Obligation
	if err := db.First(&savedObligation, o.ID).Error; err != nil ||
		savedObligation.LineID != line.ID || savedObligation.Type != "Obrigação" ||
		savedObligation.Date != "2027-01-02" || savedObligation.Description != "Resguardo" {
		t.Fatalf("obrigação não foi atualizada: %+v (%v)", savedObligation, err)
	}
	check(request("PUT", fmt.Sprintf("%s/members/%d/obligations/%d", path, m.ID+1, o.ID), `{"description":"X"}`, owner), 404)
	check(request("GET", path+"/events", "", other), 404)
	check(request("POST", path+"/events", `{"line_id":999,"title":"x","starts_at":"2027-01-02T10:00:00Z"}`, owner), 404)
	check(request("POST", path+"/lines", `{"name":"x","house_id":2}`, owner), 400)
	check(request("POST", path+"/lines", `{"name":"  "}`, owner), 400)
	w = request("GET", path+"/events", "", owner)
	check(w, 200)
	if !strings.Contains(w.Body.String(), "Mudou") {
		t.Fatal(w.Body.String())
	}
	r := httptest.NewRequest("POST", base, strings.NewReader(`{"name":"x"}`))
	r.AddCookie(owner)
	r.Header.Set("Content-Type", "text/plain")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	check(w, 400)
	allowed = false
	if err := commonadmin.UpdateUserAccess("owner@example.com", false, false, false, &allowed); err != nil {
		t.Fatal(err)
	}
	check(request("GET", path+"/lines", "", owner), 403)
	check(request("POST", path+"/events", `{}`, owner), 403)
	if err := db.Model(&common.User{}).Where("email = ?", "owner@example.com").Update("role", "admin").Error; err != nil {
		t.Fatal(err)
	}
	check(request("GET", base, "", owner), 200)
}
