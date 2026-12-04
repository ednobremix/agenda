package services

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"massage-scheduler/internal/apps/terreira/models"
)

var ErrInvalid = errors.New("dados inválidos")
var ErrLineHasEvents = errors.New("linha possui eventos")

type Service struct{ DB *gorm.DB }

func (s Service) Migrate() error {
	if err := s.DB.AutoMigrate(&models.House{}, &models.Line{}, &models.Event{}, &models.Member{}, &models.MemberSession{}, &models.Obligation{}, &models.LineMember{}); err != nil {
		return err
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var houses []models.House
		if err := tx.Where("code IS NULL OR code = ?", "").Order("id").Find(&houses).Error; err != nil {
			return err
		}
		now := tx.NowFunc()
		for _, house := range houses {
			code, err := houseCode(house, now)
			if err != nil {
				return err
			}
			if err := tx.Model(&models.House{}).Where("id = ? AND (code IS NULL OR code = ?)", house.ID, "").Update("code", code).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func houseCode(h models.House, date time.Time) (string, error) {
	name := strings.TrimSpace(h.Name)
	if name == "" {
		return "", fmt.Errorf("casa %d sem nome válido: %w", h.ID, ErrInvalid)
	}
	return fmt.Sprintf("%c%d%02d", unicode.ToUpper([]rune(name)[0]), h.ID, date.Year()%100), nil
}

func validName(s string) bool { return len(strings.TrimSpace(s)) > 0 && len(s) <= 200 }

func normalizeCPF(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	digits := strings.NewReplacer(".", "", "-", "", " ", "").Replace(value)
	if len(digits) != 11 {
		return "", ErrInvalid
	}
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			return "", ErrInvalid
		}
	}
	allEqual := true
	for i := 1; i < len(digits); i++ {
		if digits[i] != digits[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return "", ErrInvalid
	}
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(digits[i]-'0') * (10 - i)
	}
	first := (sum * 10) % 11
	if first == 10 {
		first = 0
	}
	if int(digits[9]-'0') != first {
		return "", ErrInvalid
	}
	sum = 0
	for i := 0; i < 10; i++ {
		sum += int(digits[i]-'0') * (11 - i)
	}
	second := (sum * 10) % 11
	if second == 10 {
		second = 0
	}
	if int(digits[10]-'0') != second {
		return "", ErrInvalid
	}
	return digits, nil
}

func validBirthDate(value string) bool {
	if value == "" {
		return true
	}
	date, err := time.Parse("2006-01-02", value)
	return err == nil && date.Format("2006-01-02") == value && value <= time.Now().Format("2006-01-02")
}

func validateObligation(kind, date, observations string) error {
	if len([]rune(strings.TrimSpace(kind))) > 120 || len([]rune(strings.TrimSpace(observations))) > 2000 {
		return ErrInvalid
	}
	if date != "" {
		parsed, err := time.Parse("2006-01-02", date)
		if err != nil || parsed.Format("2006-01-02") != date {
			return ErrInvalid
		}
	}
	return nil
}

func (s Service) Houses(email string) ([]models.House, error) {
	items := []models.House{}
	err := s.DB.Where("owner_email = ?", email).Order("id").Find(&items).Error
	return items, err
}

func (s Service) CreateHouse(email, name string) (models.House, error) {
	h := models.House{OwnerEmail: email, Name: strings.TrimSpace(name)}
	if email == "" || !validName(name) {
		return h, ErrInvalid
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&h).Error; err != nil {
			return err
		}
		code, err := houseCode(h, tx.NowFunc())
		if err != nil {
			return err
		}
		if err := tx.Model(&h).Update("code", code).Error; err != nil {
			return err
		}
		h.Code = &code
		return nil
	})
	return h, err
}

func (s Service) owned(db *gorm.DB, email string, houseID uint) error {
	var house models.House
	return db.Where("id = ? AND owner_email = ?", houseID, email).First(&house).Error
}

func (s Service) Lines(email string, houseID uint) ([]models.Line, error) {
	items := []models.Line{}
	if err := s.owned(s.DB, email, houseID); err != nil {
		return nil, err
	}
	err := s.DB.Where("house_id = ?", houseID).Order("id").Find(&items).Error
	if err != nil {
		return nil, err
	}
	type count struct {
		LineID uint
		Total  int64
	}
	var counts []count
	err = s.DB.Table("terreira_line_members AS lm").Select("lm.line_id, COUNT(*) AS total").
		Joins("JOIN terreira_lines AS l ON l.id = lm.line_id").
		Joins("JOIN terreira_members AS m ON m.id = lm.member_id AND m.house_id = l.house_id").
		Where("l.house_id = ?", houseID).Group("lm.line_id").Scan(&counts).Error
	if err != nil {
		return nil, err
	}
	byLine := make(map[uint]int64, len(counts))
	for _, c := range counts {
		byLine[c.LineID] = c.Total
	}
	for i := range items {
		items[i].MemberCount = byLine[items[i].ID]
	}
	return items, nil
}

func (s Service) CreateLine(email string, houseID uint, name string, subNames ...string) (models.Line, error) {
	l := models.Line{HouseID: houseID, Name: strings.TrimSpace(name)}
	if len(subNames) > 0 {
		l.SubName = strings.TrimSpace(subNames[0])
	}
	if !validName(name) || len(subNames) > 1 || (len(subNames) > 0 && len(subNames[0]) > 200) {
		return l, ErrInvalid
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.owned(tx, email, houseID); err != nil {
			return err
		}
		return tx.Create(&l).Error
	})
	return l, err
}

func (s Service) DeleteLine(email string, houseID, lineID uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.lockOwnedLine(tx, email, houseID, lineID); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&models.Event{}).Where("line_id = ?", lineID).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return ErrLineHasEvents
		}
		if err := tx.Where("line_id = ?", lineID).Delete(&models.LineMember{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Obligation{}).Where("house_id = ? AND line_id = ?", houseID, lineID).Update("line_id", 0).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND house_id = ?", lineID, houseID).Delete(&models.Line{}).Error
	})
}

func (s Service) Events(email string, houseID uint) ([]models.Event, error) {
	items := []models.Event{}
	if err := s.owned(s.DB, email, houseID); err != nil {
		return nil, err
	}
	err := s.DB.Where("house_id = ?", houseID).Order("starts_at, id").Find(&items).Error
	return items, err
}

func (s Service) CreateEvent(email string, houseID uint, event models.Event) (models.Event, error) {
	if !validName(event.Title) || event.StartsAt.IsZero() || event.LineID == 0 {
		return models.Event{}, ErrInvalid
	}
	e := models.Event{HouseID: houseID, LineID: event.LineID, Title: strings.TrimSpace(event.Title), StartsAt: event.StartsAt}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.owned(tx, email, houseID); err != nil {
			return err
		}
		var line models.Line
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND house_id = ?", e.LineID, houseID).First(&line).Error; err != nil {
			return err
		}
		return tx.Create(&e).Error
	})
	return e, err
}
