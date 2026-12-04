package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	common "massage-scheduler/internal/common/models"
)

func TestMemberEvents(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&common.User{}); err != nil {
		t.Fatal(err)
	}
	for i, email := range []string{"owner1", "owner2"} {
		user := common.User{Email: email, Username: email, GoogleID: email, HasTerreira: true}
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("user %d: %v", i, err)
		}
	}
	mux := http.NewServeMux()
	if err := RegisterRoutes(mux, db); err != nil {
		t.Fatal(err)
	}
	s := services.Service{DB: db}
	h1, err := s.CreateHouse("owner1", "Casa 1")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := s.CreateHouse("owner2", "Casa 2")
	if err != nil {
		t.Fatal(err)
	}
	m1, err := s.CreateMember("owner1", h1.ID, "Um", "password1")
	if err != nil {
		t.Fatal(err)
	}
	m2, err := s.CreateMember("owner2", h2.ID, "Dois", "password2")
	if err != nil {
		t.Fatal(err)
	}
	cookie := func(h models.House, m models.Member, password string) *http.Cookie {
		t.Helper()
		token, err := s.Login(*h.Code, m.Code, password)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: "terreira_member_session", Value: token}
	}
	c1, c2 := cookie(h1, m1, "password1"), cookie(h2, m2, "password2")
	request := func(method, path string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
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
	path := "/terreira/api/member/events"
	check(request("GET", path, nil), 401)
	check(request("GET", path, &http.Cookie{Name: c1.Name, Value: "invalid"}), 401)
	w := request("GET", path, c1)
	check(w, 200)
	if w.Body.String() != "[]\n" {
		t.Fatalf("empty: %s", w.Body.String())
	}
	line1, err := s.CreateLine("owner1", h1.ID, "Linha 1")
	if err != nil {
		t.Fatal(err)
	}
	line2, err := s.CreateLine("owner2", h2.ID, "Linha 2")
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	late, err := s.CreateEvent("owner1", h1.ID, models.Event{LineID: line1.ID, Title: "Mais tarde", StartsAt: date.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	early, err := s.CreateEvent("owner1", h1.ID, models.Event{LineID: line1.ID, Title: "Mais cedo", StartsAt: date})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateEvent("owner2", h2.ID, models.Event{LineID: line2.ID, Title: "Outra casa", StartsAt: date})
	if err != nil {
		t.Fatal(err)
	}
	w = request("GET", path+"?house_id=2", c1)
	check(w, 200)
	if w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers: %v", w.Header())
	}
	var events []models.Event
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0] != early || events[1] != late {
		t.Fatalf("events: %+v", events)
	}
	w = request("GET", path, c2)
	check(w, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0] != other {
		t.Fatalf("other house: %+v", events)
	}
	check(request("POST", path, c1), 405)
	check(request("POST", "/terreira/api/member/logout", c1), 204)
	check(request("GET", path, c1), 401)
	if err := db.Model(&models.MemberSession{}).Where("member_id = ?", m2.ID).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	check(request("GET", path, c2), 401)
	c2 = cookie(h2, m2, "password2")
	if err := db.Model(&common.User{}).Where("email = ?", "owner2").Update("has_terreira", false).Error; err != nil {
		t.Fatal(err)
	}
	check(request("GET", path, c2), 401)
}
