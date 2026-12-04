package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
	"massage-scheduler/internal/common/auth"
	common "massage-scheduler/internal/common/models"
)

func TestAdminHouses(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil { t.Fatal(err) }
	sqlDB, err := db.DB()
	if err != nil { t.Fatal(err) }
	defer sqlDB.Close()
	old := common.GORM
	common.GORM = db
	defer func() { common.GORM = old }()
	if err := db.AutoMigrate(&common.User{}); err != nil { t.Fatal(err) }
	users := []common.User{{Email: "admin@example.com", Username: "admin", GoogleID: "admin", Role: "admin"}, {Email: "owner@example.com", Username: "owner", GoogleID: "owner", HasTerreira: true}}
	if err := db.Create(&users).Error; err != nil { t.Fatal(err) }
	mux := http.NewServeMux()
	if err := RegisterRoutes(mux, db); err != nil { t.Fatal(err) }
	code := "secret-house-code"
	house := models.House{Name: "Casa", OwnerEmail: "owner@example.com", Code: &code}
	if err := db.Create(&house).Error; err != nil { t.Fatal(err) }
	if err := db.Create(&models.Member{HouseID: house.ID, Name: "Membro", Code: "secret-member-code", PasswordHash: "secret-hash"}).Error; err != nil { t.Fatal(err) }
	if err := db.Create(&models.Obligation{HouseID: house.ID, MemberID: 1, Description: "secret-obligation"}).Error; err != nil { t.Fatal(err) }
	request := func(email string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/terreira/api/admin/houses", nil)
		if email != "" {
			w := httptest.NewRecorder()
			if err := auth.SetSessionCookie(w, r, email, "admin"); err != nil { t.Fatal(err) }
			r.AddCookie(w.Result().Cookies()[0])
		}
		w := httptest.NewRecorder(); mux.ServeHTTP(w, r); return w
	}
	if got := request("").Code; got != 401 { t.Fatalf("anônimo: %d", got) }
	if got := request("owner@example.com").Code; got != 403 { t.Fatalf("proprietário: %d", got) }
	w := request("admin@example.com")
	if w.Code != 200 { t.Fatalf("admin: %d %s", w.Code, w.Body.String()) }
	var result []struct { Name string `json:"name"`; Owner string `json:"owner_email"`; Members []struct { Name string `json:"name"` } `json:"members"` }
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil { t.Fatal(err) }
	if len(result) != 1 || result[0].Name != "Casa" || result[0].Owner != "owner@example.com" || len(result[0].Members) != 1 || result[0].Members[0].Name != "Membro" { t.Fatalf("listagem: %s", w.Body.String()) }
	if strings.Contains(w.Body.String(), "secret") { t.Fatalf("dados sensíveis: %s", w.Body.String()) }
}