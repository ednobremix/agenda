package routers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
	common "massage-scheduler/internal/common/models"
)

func TestDeleteLine(t *testing.T) {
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
	for i, email := range []string{"owner", "other", "disabled"} {
		if err := db.Create(&common.User{Email: email, Username: fmt.Sprint("u", i), GoogleID: fmt.Sprint("g", i), HasTerreira: email != "disabled"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	if err := RegisterRoutes(mux, db); err != nil {
		t.Fatal(err)
	}
	s := services.Service{DB: db}
	h1, err := s.CreateHouse("owner", "One")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := s.CreateHouse("other", "Two")
	if err != nil {
		t.Fatal(err)
	}
	l1, err := s.CreateLine("owner", h1.ID, "One")
	if err != nil {
		t.Fatal(err)
	}
	l2, err := s.CreateLine("owner", h1.ID, "Two")
	if err != nil {
		t.Fatal(err)
	}
	l3, err := s.CreateLine("other", h2.ID, "Three")
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.CreateMember("owner", h1.ID, "Member", "password1")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []models.Line{l1, l2} {
		if err := s.SetLineMember("owner", h1.ID, line.ID, m.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	e, err := s.CreateEvent("owner", h1.ID, models.Event{LineID: l2.ID, Title: "Event", StartsAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	cookie := func(email string) *http.Cookie {
		w := httptest.NewRecorder()
		if err := auth.SetSessionCookie(w, httptest.NewRequest("GET", "/", nil), email, "user"); err != nil {
			t.Fatal(err)
		}
		return w.Result().Cookies()[0]
	}
	owner, other, disabled := cookie("owner"), cookie("other"), cookie("disabled")
	path := func(h, l uint) string { return fmt.Sprintf("/terreira/api/houses/%d/lines/%d", h, l) }
	request := func(path string, c *http.Cookie, origin string, status int) {
		t.Helper()
		r := httptest.NewRequest("DELETE", path, nil)
		if c != nil {
			r.AddCookie(c)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("DELETE %s: got %d want %d: %s", path, w.Code, status, w.Body.String())
		}
		if status == 204 && w.Body.Len() != 0 {
			t.Fatalf("unexpected body: %s", w.Body.String())
		}
	}
	request(path(h1.ID, l1.ID), nil, "", 401)
	request(path(h1.ID, l1.ID), disabled, "", 403)
	request(path(h1.ID, l1.ID), other, "", 404)
	request(path(h1.ID, l1.ID), owner, "https://evil.example", 403)
	request(path(h1.ID, l3.ID), owner, "", 404)
	request(path(h1.ID, 0), owner, "", 400)
	request(path(h1.ID, l2.ID), owner, "", 409)
	var count int64
	if err := db.Model(&models.LineMember{}).Where("line_id = ?", l2.ID).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("conflict changed links: %d %v", count, err)
	}
	if err := db.First(&models.Event{}, e.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&models.Line{}, l2.ID).Error; err != nil {
		t.Fatal(err)
	}
	request(path(h1.ID, l1.ID), owner, "", 204)
	request(path(h1.ID, l1.ID), owner, "", 404)
	if err := db.Model(&models.LineMember{}).Where("line_id = ?", l1.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("links remain: %d %v", count, err)
	}
	if err := db.First(&models.Member{}, m.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&models.Line{}, l3.ID).Error; err != nil {
		t.Fatal(err)
	}
}
