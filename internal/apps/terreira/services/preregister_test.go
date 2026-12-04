package services

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
	"massage-scheduler/internal/apps/terreira/models"
)

func TestPreregisterLegacyHouseAndLargeID(t *testing.T) {
	s := testHouseService(t)
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	house := models.House{OwnerEmail: "owner", Name: "Casa"}
	if err := s.DB.Create(&house).Error; err != nil {
		t.Fatal(err)
	}
	old := models.Member{ID: 9999, HouseID: house.ID, Name: "Antigo", Code: "old-code", PasswordHash: "old-hash"}
	if err := s.DB.Create(&old).Error; err != nil {
		t.Fatal(err)
	}
	m, err := s.PreregisterMember("owner", house.ID, " Novo ")
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != 10000 || m.Code != "10000" || m.Name != "Novo" {
		t.Fatalf("unexpected member: %+v", m)
	}
	if err := s.DB.First(&house, house.ID).Error; err != nil || house.Code == nil {
		t.Fatalf("missing house code: %+v, %v", house, err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(m.PasswordHash), []byte(*house.Code+"123")); err != nil {
		t.Fatal(err)
	}
	var saved models.Member
	if err := s.DB.First(&saved, old.ID).Error; err != nil || saved.Code != old.Code || saved.PasswordHash != old.PasswordHash {
		t.Fatalf("legacy member changed: %+v, %v", saved, err)
	}
}

func TestPreregisterCollisionRollsBack(t *testing.T) {
	s := testHouseService(t)
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	house := models.House{OwnerEmail: "owner", Name: "Casa"}
	if err := s.DB.Create(&house).Error; err != nil {
		t.Fatal(err)
	}
	old := models.Member{HouseID: house.ID, Name: "Antigo", Code: "0002", PasswordHash: "old-hash"}
	if err := s.DB.Create(&old).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.PreregisterMember("owner", house.ID, "Novo"); err == nil {
		t.Fatal("expected code collision")
	}
	var count int64
	if err := s.DB.Model(&models.Member{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("unexpected member count: %d, %v", count, err)
	}
	var saved models.House
	if err := s.DB.First(&saved, house.ID).Error; err != nil || saved.Code != nil {
		t.Fatalf("house code not rolled back: %+v, %v", saved, err)
	}
}
