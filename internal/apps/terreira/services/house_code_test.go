package services

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
)

func testHouseService(t *testing.T) Service {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return Service{DB: db}
}

func TestHouseCodeCreationAndRename(t *testing.T) {
	s := testHouseService(t)
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	h, err := s.CreateHouse("owner@example.com", "  áCasa  ")
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("Á%d%02d", h.ID, time.Now().Year()%100)
	if h.Code == nil || *h.Code != want {
		t.Fatalf("code = %v, want %s", h.Code, want)
	}
	if _, err := s.OwnerEdit("owner@example.com", h.ID, 0, 0, "house", "Nova", "", models.Event{}, nil); err != nil {
		t.Fatal(err)
	}
	var saved models.House
	if err := s.DB.First(&saved, h.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Code == nil || *saved.Code != want {
		t.Fatalf("code changed: %v", saved.Code)
	}
}

func TestHouseCodeLegacyMigration(t *testing.T) {
	s := testHouseService(t)
	if err := s.DB.AutoMigrate(&models.House{}); err != nil {
		t.Fatal(err)
	}
	existing, empty := "existing", ""
	houses := []models.House{{Name: "Antiga", OwnerEmail: "a"}, {Name: "Outra", OwnerEmail: "b", Code: &empty}, {Name: "Preservada", OwnerEmail: "c", Code: &existing}}
	for i := range houses {
		if err := s.DB.Create(&houses[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := s.Migrate(); err != nil {
			t.Fatal(err)
		}
	}
	for i, h := range houses {
		var saved models.House
		if err := s.DB.First(&saved, h.ID).Error; err != nil {
			t.Fatal(err)
		}
		want := existing
		if i < 2 {
			want = fmt.Sprintf("%s%d%02d", []string{"A", "O"}[i], h.ID, time.Now().Year()%100)
		}
		if saved.Code == nil || *saved.Code != want {
			t.Fatalf("house %d: code = %v, want %s", h.ID, saved.Code, want)
		}
	}
}

func TestEnsureHouseCodeAndCollision(t *testing.T) {
	s := testHouseService(t)
	s.DB.NowFunc = func() time.Time { return time.Date(2007, 1, 1, 0, 0, 0, 0, time.UTC) }
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	existing := "A207"
	first := models.House{OwnerEmail: "a", Name: "Existente", Code: &existing}
	second := models.House{OwnerEmail: "b", Name: "Antiga"}
	if err := s.DB.Create(&first).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.DB.Create(&second).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.EnsureHouseCode(second.ID); err == nil {
		t.Fatal("expected collision error")
	}
	var saved models.House
	if err := s.DB.First(&saved, second.ID).Error; err != nil || saved.Code != nil {
		t.Fatalf("collision changed legacy house: %+v, %v", saved, err)
	}
	if err := s.DB.Model(&first).Update("code", "old-code").Error; err != nil {
		t.Fatal(err)
	}
	saved, err := s.EnsureHouseCode(second.ID)
	if err != nil || saved.Code == nil || *saved.Code != "A207" {
		t.Fatalf("unexpected code: %+v, %v", saved, err)
	}
	if _, err := s.OwnerEdit("b", second.ID, 0, 0, "house", "Nova", "", models.Event{}, nil); err != nil {
		t.Fatal(err)
	}
	saved, err = s.EnsureHouseCode(second.ID)
	if err != nil || saved.Code == nil || *saved.Code != "A207" {
		t.Fatalf("code changed: %+v, %v", saved, err)
	}
}
