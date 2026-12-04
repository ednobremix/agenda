package routers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	common "massage-scheduler/internal/common/models"
)

func TestMemberAuthenticationAndIsolation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err := db.AutoMigrate(&common.User{}); err != nil {
		t.Fatal(err)
	}
	for i, email := range []string{"owner", "owner2"} {
		if err := db.Create(&common.User{Email: email, Username: fmt.Sprint("memberuser", i), GoogleID: fmt.Sprint("membergoogle", i), HasTerreira: true}).Error; err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	if err := RegisterRoutes(mux, db); err != nil {
		t.Fatal(err)
	}
	s := services.Service{DB: db}
	h1, err := s.CreateHouse("owner", "Casa 1")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := s.CreateHouse("owner2", "Casa 2")
	if err != nil {
		t.Fatal(err)
	}
	h1, err = s.EnsureHouseCode(h1.ID)
	if err != nil {
		t.Fatal(err)
	}
	h2, err = s.EnsureHouseCode(h2.ID)
	if err != nil {
		t.Fatal(err)
	}
	m1, err := s.CreateMember("owner", h1.ID, "Um", "password1")
	if err != nil {
		t.Fatal(err)
	}
	m2, err := s.CreateMember("owner", h1.ID, "Dois", "password2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateMember("owner2", h1.ID, "Intruso", "password1"); err == nil {
		t.Fatal("other owner created member")
	}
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
			t.Fatalf("got %d want %d: %s", w.Code, status, w.Body.String())
		}
	}
	login := func(house, code, password string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"house_code": house, "member_code": code, "password": password})
		return request("POST", "/terreira/api/member/login", string(body), nil)
	}
	check(login(*h2.Code, m1.Code, "password1"), 401)
	check(login(*h1.Code, m1.Code, "wrong"), 401)
	w := login(*h1.Code, m1.Code, "password1")
	check(w, 204)
	c1 := w.Result().Cookies()[0]
	if !c1.Secure || !c1.HttpOnly || c1.SameSite != http.SameSiteStrictMode {
		t.Fatal("insecure cookie")
	}
	server := httptest.NewServer(mux)
	defer server.Close()
	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	serverURL.Host = "localhost:" + serverURL.Port()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}
	body, _ := json.Marshal(map[string]string{"house_code": *h1.Code, "member_code": m1.Code, "password": "password1"})
	response, err := client.Post(serverURL.String()+"/terreira/api/member/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 204 {
		t.Fatalf("local login: %d", response.StatusCode)
	}
	response, err = client.Get(serverURL.String() + "/terreira/api/member/profile")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("local profile: %d", response.StatusCode)
	}
	w = login(*h1.Code, m2.Code, "password2")
	check(w, 204)
	c2 := w.Result().Cookies()[0]
	base := "/terreira/api/member"
	line, err := s.CreateLine("owner", h1.ID, "Qualquer")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetLineMember("owner", h1.ID, line.ID, m1.ID, true); err != nil {
		t.Fatal(err)
	}
	linePath := fmt.Sprintf("%s/lines/%d", base, line.ID)
	payload := `{"guia1":"A","guia2":"B","cabeca":"C","corpo":"D","passagem":"E","bara":"F","data_inicio":"2020","mae_pai_santo":"G","madrinha_padrinho":"H"}`
	check(request("GET", linePath, "", nil), 401)
	check(request("GET", linePath, "", c2), 404)
	check(request("PUT", linePath, payload, c1), 200)
	check(request("PUT", linePath, `{"guia1":42}`, c1), 400)
	stored, err := s.OwnerMemberLine("owner", h1.ID, m1.ID, line.ID, nil)
	if err != nil || stored.Guia1 != "A" || stored.Guia2 != "B" || stored.Cabeca != "C" || stored.Corpo != "D" || stored.Passagem != "E" || stored.Bara != "F" || stored.DataInicio != "2020" || stored.MaePaiSanto != "G" || stored.MadrinhaPadrinho != "H" {
		t.Fatalf("owner read: %+v %v", stored, err)
	}
	if err := s.SetLineMember("owner", h1.ID, line.ID, m2.ID, true); err != nil {
		t.Fatal(err)
	}
	w = request("GET", linePath, "", c2)
	check(w, 200)
	if strings.Contains(w.Body.String(), `"guia1":"A"`) {
		t.Fatal(w.Body.String())
	}
	if err := s.SetLineMember("owner", h1.ID, line.ID, m2.ID, false); err != nil {
		t.Fatal(err)
	}
	w = request("GET", base+"/lines", "", c1)
	check(w, 200)
	if !strings.Contains(w.Body.String(), `"guia1":"A"`) || !strings.Contains(w.Body.String(), `"line_name":"Qualquer"`) {
		t.Fatal(w.Body.String())
	}
	empty := `{"guia1":"","guia2":"","cabeca":"","corpo":"","passagem":"","bara":"","data_inicio":"","mae_pai_santo":"","madrinha_padrinho":""}`
	check(request("PUT", linePath, empty, c1), 200)
	stored, err = s.OwnerMemberLine("owner", h1.ID, m1.ID, line.ID, nil)
	if err != nil || stored.LineData != (models.LineData{}) {
		t.Fatalf("clear: %+v %v", stored, err)
	}
	check(request("GET", linePath, "", c2), 404)
	check(request("GET", base+"/profile", "", nil), 401)
	check(request("GET", "/terreira/api/houses", "", c1), 401)
	check(request("PUT", base+"/profile", `{"name":"Novo","house_id":2}`, c1), 400)
	w = request("PUT", base+"/profile", `{"name":"Novo","address":"Rua Um, 10","phone":"(51) 99999-0000","birth_date":"1990-05-06","cpf":"529.982.247-25"}`, c1)
	check(w, 200)
	var profile models.Member
	if err := json.Unmarshal(w.Body.Bytes(), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Name != "Novo" || profile.Address != "Rua Um, 10" || profile.Phone != "(51) 99999-0000" || profile.BirthDate != "1990-05-06" || profile.CPF != "52998224725" {
		t.Fatalf("profile: %+v", profile)
	}
	check(request("PUT", base+"/profile", `{"name":"Novo","address":"","phone":"","birth_date":"","cpf":"111.111.111-11"}`, c1), 400)
	check(request("PUT", base+"/profile", `{"name":"Novo"}`, c1), 200)
	w = login(*h1.Code, m1.Code, "password1")
	check(w, 204)
	secondSession := w.Result().Cookies()[0]
	check(request("POST", base+"/password", `{"current_password":"wrong","new_password":"newpassword"}`, c1), 401)
	check(request("POST", base+"/password", `{"current_password":"password1","new_password":"short"}`, c1), 400)
	check(request("POST", base+"/password", `{"current_password":"password1","new_password":"newpassword"}`, c1), 204)
	check(request("GET", base+"/profile", "", c1), 200)
	check(request("GET", base+"/profile", "", secondSession), 401)
	check(login(*h1.Code, m1.Code, "password1"), 401)
	check(login(*h1.Code, m1.Code, "newpassword"), 204)
	w = request("POST", base+"/obligations", `{"description":"Minha"}`, c1)
	check(w, 201)
	var o models.Obligation
	if err := json.Unmarshal(w.Body.Bytes(), &o); err != nil {
		t.Fatal(err)
	}
	check(request("PUT", fmt.Sprintf("%s/obligations/%d", base, o.ID), `{"description":"Intrusão"}`, c2), 404)
	w = request("GET", base+"/obligations", "", c2)
	check(w, 200)
	if strings.Contains(w.Body.String(), "Minha") {
		t.Fatal(w.Body.String())
	}
	w = request("POST", base+"/obligations", fmt.Sprintf(`{"line_id":%d,"type":"Obrigação","date":"2027-01-02","observations":"Resguardo"}`, line.ID), c1)
	check(w, 201)
	var detailed models.Obligation
	if err := json.Unmarshal(w.Body.Bytes(), &detailed); err != nil {
		t.Fatal(err)
	}
	if detailed.LineID != line.ID || detailed.Type != "Obrigação" || detailed.Date != "2027-01-02" || detailed.Description != "Resguardo" {
		t.Fatalf("obligation: %+v", detailed)
	}
	check(request("POST", base+"/obligations", `{"line_id":999,"type":"Obrigação","date":"2027-01-02","observations":"Resguardo"}`, c1), 404)
	check(request("PUT", fmt.Sprintf("%s/obligations/%d", base, detailed.ID), fmt.Sprintf(`{"line_id":%d,"type":"Alterada","date":"2027-02-03","observations":"Atualizada"}`, line.ID), c1), 200)
	check(request("POST", base+"/logout", "", c1), 204)
	check(request("GET", base+"/profile", "", c1), 401)
	if err := db.Model(&common.User{}).Where("email = ?", "owner").Update("has_terreira", false).Error; err != nil {
		t.Fatal(err)
	}
	check(request("GET", base+"/profile", "", c2), 401)
	check(login(*h1.Code, m2.Code, "password2"), 401)
}
