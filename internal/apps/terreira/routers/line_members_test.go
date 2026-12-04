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
	"massage-scheduler/internal/common/auth"
	common "massage-scheduler/internal/common/models"
)

func TestLineMembers(t *testing.T) {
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
	l3, err := s.CreateLine("other", h2.ID, "Other")
	if err != nil {
		t.Fatal(err)
	}
	m1, err := s.CreateMember("owner", h1.ID, "One", "password1")
	if err != nil {
		t.Fatal(err)
	}
	m2, err := s.CreateMember("owner", h1.ID, "Two", "password2")
	if err != nil {
		t.Fatal(err)
	}
	m3, err := s.CreateMember("other", h2.ID, "Other", "password3")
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
	request := func(method, path string, c *http.Cookie, origin string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		if c != nil {
			r.AddCookie(c)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	base := fmt.Sprintf("/terreira/api/houses/%d", h1.ID)
	line := func(id uint) string { return fmt.Sprintf("%s/lines/%d/members", base, id) }
	link := func(l, m uint) string { return fmt.Sprintf("%s/%d", line(l), m) }
	w := request("GET", base+"/lines", owner, "", 200)
	var initial []models.Line
	if err := json.Unmarshal(w.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if len(initial) != 2 || initial[0].MemberCount != 0 || initial[1].MemberCount != 0 || !strings.Contains(w.Body.String(), `"member_count":0`) {
		t.Fatal(w.Body.String())
	}
	request("GET", line(l1.ID), other, "", 404)
	request("PUT", link(l1.ID, m1.ID), nil, "", 401)
	request("PUT", link(l1.ID, m1.ID), disabled, "", 403)
	request("PUT", link(l1.ID, m1.ID), other, "", 404)
	request("PUT", link(l1.ID, m1.ID), owner, "https://evil.example", 403)
	request("PUT", link(l3.ID, m1.ID), owner, "", 404)
	request("PUT", link(l1.ID, m3.ID), owner, "", 404)
	request("DELETE", link(l1.ID, m3.ID), owner, "", 404)
	request("GET", line(l3.ID), owner, "", 404)
	request("PUT", line(l1.ID)+"/0", owner, "", 400)
	request("PUT", link(l1.ID, m1.ID), owner, "", 204)
	request("PUT", link(l1.ID, m1.ID), owner, "", 204)
	detail := fmt.Sprintf("%s/members/%d/lines/%d", base, m1.ID, l1.ID)
	payload := `{"guia1":"individual","guia2":"","cabeca":"","corpo":"","passagem":"","bara":"","data_inicio":"","mae_pai_santo":"","madrinha_padrinho":""}`
	putDetail := func(c *http.Cookie, body, origin string, status int) {
		t.Helper()
		r := httptest.NewRequest("PUT", detail, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if c != nil {
			r.AddCookie(c)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("PUT detail: %d want %d: %s", w.Code, status, w.Body.String())
		}
	}
	request("GET", detail, nil, "", 401)
	request("GET", detail, disabled, "", 403)
	request("GET", detail, other, "", 404)
	putDetail(other, payload, "", 404)
	putDetail(owner, payload, "https://evil.example", 403)
	putDetail(owner, `{"guia1":null}`, "", 400)
	putDetail(owner, payload, "", 200)
	request("PUT", link(l1.ID, m1.ID), owner, "", 204)
	if w := request("GET", detail, owner, "", 200); !strings.Contains(w.Body.String(), `"guia1":"individual"`) {
		t.Fatal(w.Body.String())
	}
	request("GET", fmt.Sprintf("%s/members/%d/lines/%d", base, m2.ID, l1.ID), owner, "", 404)
	request("GET", fmt.Sprintf("%s/members/%d/lines/%d", base, m1.ID, l3.ID), owner, "", 404)
	request("PUT", link(l1.ID, m2.ID), owner, "", 204)
	request("PUT", link(l2.ID, m1.ID), owner, "", 204)
	checkCounts := func(a, b int64) {
		t.Helper()
		w := request("GET", base+"/lines", owner, "", 200)
		var lines []models.Line
		if err := json.Unmarshal(w.Body.Bytes(), &lines); err != nil {
			t.Fatal(err)
		}
		if len(lines) != 2 || lines[0].MemberCount != a || lines[1].MemberCount != b {
			t.Fatalf("counts: %s", w.Body.String())
		}
	}
	checkCounts(2, 1)
	w = request("GET", line(l1.ID), owner, "", 200)
	var members []models.Member
	if err := json.Unmarshal(w.Body.Bytes(), &members); err != nil {
		t.Fatal(err)
	}
	if len(members) != 2 || members[0].ID != m1.ID || members[1].ID != m2.ID || strings.Contains(w.Body.String(), "password") {
		t.Fatal(w.Body.String())
	}
	request("DELETE", link(l1.ID, m1.ID), owner, "", 204)
	request("DELETE", link(l1.ID, m1.ID), owner, "", 204)
	checkCounts(1, 1)
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	checkCounts(1, 1)
}

func TestLegacyLineMemberMigration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.Exec("CREATE TABLE terreira_line_members (line_id integer, member_id integer, PRIMARY KEY (line_id, member_id))").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO terreira_line_members (line_id, member_id) VALUES (1, 2)").Error; err != nil {
		t.Fatal(err)
	}
	s := services.Service{DB: db}
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	var link models.LineMember
	if err := db.Where("line_id = ? AND member_id = ?", 1, 2).First(&link).Error; err != nil {
		t.Fatal(err)
	}
	if link.Guia1 != "" || link.MadrinhaPadrinho != "" {
		t.Fatalf("legacy fields: %+v", link)
	}
	if err := db.Model(&link).Update("guia1", "preservado").Error; err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.Where("line_id = ? AND member_id = ?", 1, 2).First(&link).Error; err != nil || link.Guia1 != "preservado" {
		t.Fatalf("migration lost data: %+v %v", link, err)
	}
}
