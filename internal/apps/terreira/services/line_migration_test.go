package services

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
)

func TestLineSubNameMigration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.Exec("CREATE TABLE terreira_lines (id integer primary key, house_id integer not null, name text not null)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO terreira_lines (id, house_id, name) VALUES (1, 1, 'Antiga')").Error; err != nil {
		t.Fatal(err)
	}
	s := Service{DB: db}
	for i := 0; i < 2; i++ {
		if err := s.Migrate(); err != nil {
			t.Fatal(err)
		}
	}
	var line models.Line
	if err := db.First(&line, 1).Error; err != nil || line.Name != "Antiga" || line.SubName != "" {
		t.Fatalf("linha antiga: %+v (%v)", line, err)
	}
}
