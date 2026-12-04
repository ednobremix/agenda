package handlers

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	terreiramodels "massage-scheduler/internal/apps/terreira/models"
	common "massage-scheduler/internal/common/models"
)

func TestCreateTerreiraHouse(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:terreira-admin-test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&common.User{}, &terreiramodels.House{}); err != nil {
		t.Fatal(err)
	}
	old := common.GORM
	common.GORM = db
	t.Cleanup(func() { common.GORM = old })
	request := func(body string) int {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		HandleCreateTerreiraHouse(w, r)
		return w.Code
	}
	if got := request(`{"email":"owner@example.com","name":"Casa"}`); got != 201 {
		t.Fatal(got)
	}
	var user common.User
	if err := db.Where("email = ?", "owner@example.com").First(&user).Error; err != nil || !user.HasTerreira {
		t.Fatalf("usuário não liberado: %v", err)
	}
	var house terreiramodels.House
	if err := db.Where("owner_email = ?", user.Email).First(&house).Error; err != nil || house.Name != "Casa" {
		t.Fatalf("casa não cadastrada: %v", err)
	}
	if want := fmt.Sprintf("C%d%02d", house.ID, time.Now().Year()%100); house.Code == nil || *house.Code != want {
		t.Fatalf("código não gerado no cadastro: %v, esperado %s", house.Code, want)
	}
	if got := request(`{"email":"owner@example.com","name":"Casa"}`); got != 409 {
		t.Fatal(got)
	}
	if got := request(`{"email":"inválido","name":"Casa"}`); got != 400 {
		t.Fatal(got)
	}
}
