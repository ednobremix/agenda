package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"massage-scheduler/internal/apps/terreira/models"
)

var ErrCredentials = errors.New("credenciais inválidas")

func randomCode() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// EnsureHouseCode assigns a code to an existing house without changing its owner.
func (s Service) EnsureHouseCode(houseID uint) (models.House, error) {
	var house models.House
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&house, houseID).Error; err != nil {
			return err
		}
		if house.Code != nil && *house.Code != "" {
			return nil
		}
		code, err := houseCode(house, tx.NowFunc())
		if err != nil {
			return err
		}
		if err := tx.Model(&models.House{}).Where("id = ? AND (code IS NULL OR code = ?)", houseID, "").Update("code", code).Error; err != nil {
			return err
		}
		return tx.First(&house, houseID).Error
	})
	return house, err
}

func (s Service) OwnerHouseCode(email string, houseID uint) (models.House, error) {
	if err := s.owned(s.DB, email, houseID); err != nil {
		return models.House{}, err
	}
	return s.EnsureHouseCode(houseID)
}

func (s Service) CreateMember(email string, houseID uint, name, password string) (models.Member, error) {
	if !validName(name) || len(password) < 8 || len(password) > 72 {
		return models.Member{}, ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.Member{}, err
	}
	code, err := randomCode()
	if err != nil {
		return models.Member{}, err
	}
	m := models.Member{HouseID: houseID, Name: strings.TrimSpace(name), Code: code, PasswordHash: string(hash)}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.owned(tx, email, houseID); err != nil {
			return err
		}
		return tx.Create(&m).Error
	})
	return m, err
}

func (s Service) PreregisterMember(email string, houseID uint, name string) (models.Member, error) {
	if !validName(name) {
		return models.Member{}, ErrInvalid
	}
	var m models.Member
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var house models.House
		if err := tx.Where("id = ? AND owner_email = ?", houseID, email).First(&house).Error; err != nil {
			return err
		}
		if house.Code == nil || *house.Code == "" {
			code, err := houseCode(house, tx.NowFunc())
			if err != nil {
				return err
			}
			if err := tx.Model(&models.House{}).Where("id = ? AND (code IS NULL OR code = ?)", houseID, "").Update("code", code).Error; err != nil {
				return err
			}
			if err := tx.First(&house, houseID).Error; err != nil {
				return err
			}
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*house.Code+"123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		code, err := randomCode()
		if err != nil {
			return err
		}
		m = models.Member{HouseID: houseID, Name: strings.TrimSpace(name), Code: code, PasswordHash: string(hash)}
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		m.Code = fmt.Sprintf("%04d", m.ID)
		return tx.Model(&m).Update("code", m.Code).Error
	})
	return m, err
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s Service) Login(houseCode, memberCode, password string) (string, error) {
	var m models.Member
	err := s.activeMembers().Where("terreira_houses.code = ? AND terreira_members.code = ?", houseCode, memberCode).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrCredentials
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(m.PasswordHash), []byte(password)) != nil {
		return "", ErrCredentials
	}
	token, err := randomCode()
	if err != nil {
		return "", err
	}
	err = s.DB.Create(&models.MemberSession{TokenHash: tokenHash(token), MemberID: m.ID, ExpiresAt: time.Now().Add(12 * time.Hour)}).Error
	return token, err
}

func (s Service) SessionMember(token string) (models.Member, error) {
	var m models.Member
	if len(token) != 32 {
		return m, ErrCredentials
	}
	err := s.activeMembers().Joins("JOIN terreira_member_sessions ON terreira_member_sessions.member_id = terreira_members.id").Where("terreira_member_sessions.token_hash = ? AND terreira_member_sessions.expires_at > ?", tokenHash(token), time.Now()).First(&m).Error
	return m, err
}

func (s Service) activeMembers() *gorm.DB {
	return s.DB.Model(&models.Member{}).Joins("JOIN terreira_houses ON terreira_houses.id = terreira_members.house_id").Joins("JOIN users ON users.email = terreira_houses.owner_email AND users.deleted_at IS NULL").Where("users.has_terreira = ? OR users.role = ?", true, "admin")
}

func (s Service) Logout(token string) error {
	return s.DB.Where("token_hash = ?", tokenHash(token)).Delete(&models.MemberSession{}).Error
}

func (s Service) UpdateMember(m models.Member, name string) (models.Member, error) {
	if !validName(name) {
		return m, ErrInvalid
	}
	err := s.DB.Model(&models.Member{}).Where("id = ? AND house_id = ?", m.ID, m.HouseID).Update("name", strings.TrimSpace(name)).Error
	m.Name = strings.TrimSpace(name)
	return m, err
}

func (s Service) UpdateMemberProfile(m models.Member, name, address, phone, birthDate, cpf string) (models.Member, error) {
	address = strings.TrimSpace(address)
	phone = strings.TrimSpace(phone)
	birthDate = strings.TrimSpace(birthDate)
	cpf, err := normalizeCPF(cpf)
	if err != nil || !validName(name) || len([]rune(address)) > 500 || len(phone) > 40 || !validBirthDate(birthDate) {
		return m, ErrInvalid
	}
	m.Name, m.Address, m.Phone, m.BirthDate, m.CPF = strings.TrimSpace(name), address, phone, birthDate, cpf
	err = s.DB.Model(&models.Member{}).Where("id = ? AND house_id = ?", m.ID, m.HouseID).
		Updates(map[string]any{
			"name": m.Name, "address": m.Address, "phone": m.Phone,
			"birth_date": m.BirthDate, "cpf": m.CPF,
		}).Error
	return m, err
}

func (s Service) ChangeMemberPassword(m models.Member, currentPassword, newPassword, sessionToken string) error {
	if len(newPassword) < 8 || len(newPassword) > 72 {
		return ErrInvalid
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var current models.Member
		if err := tx.Where("id = ? AND house_id = ?", m.ID, m.HouseID).First(&current).Error; err != nil {
			return err
		}
		if bcrypt.CompareHashAndPassword([]byte(current.PasswordHash), []byte(currentPassword)) != nil {
			return ErrCredentials
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if err := tx.Model(&current).Update("password_hash", string(hash)).Error; err != nil {
			return err
		}
		return tx.Where("member_id = ? AND token_hash <> ?", m.ID, tokenHash(sessionToken)).Delete(&models.MemberSession{}).Error
	})
}

func (s Service) Obligations(m models.Member) ([]models.Obligation, error) {
	items := []models.Obligation{}
	err := s.DB.Where("house_id = ? AND member_id = ?", m.HouseID, m.ID).Order("id").Find(&items).Error
	return items, err
}

func (s Service) MemberEvents(m models.Member) ([]models.Event, error) {
	items := []models.Event{}
	err := s.DB.Where("house_id = ?", m.HouseID).Order("starts_at, id").Find(&items).Error
	return items, err
}

func (s Service) SaveObligation(m models.Member, id uint, description string) (models.Obligation, error) {
	if err := validateObligation("", "", description); err != nil {
		return models.Obligation{}, err
	}
	o := models.Obligation{HouseID: m.HouseID, MemberID: m.ID, Description: strings.TrimSpace(description)}
	if id == 0 {
		err := s.DB.Create(&o).Error
		return o, err
	}
	result := s.DB.Model(&models.Obligation{}).Where("id = ? AND house_id = ? AND member_id = ?", id, m.HouseID, m.ID).Update("description", o.Description)
	if result.Error != nil {
		return o, result.Error
	}
	if result.RowsAffected == 0 {
		return o, gorm.ErrRecordNotFound
	}
	o.ID = id
	return o, nil
}

func (s Service) SaveMemberObligation(m models.Member, id, lineID uint, kind, date, observations string) (models.Obligation, error) {
	if err := validateObligation(kind, date, observations); err != nil {
		return models.Obligation{}, err
	}
	o := models.Obligation{HouseID: m.HouseID, MemberID: m.ID, LineID: lineID, Type: strings.TrimSpace(kind), Date: date, Description: strings.TrimSpace(observations)}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if lineID != 0 {
			var count int64
			if err := tx.Table("terreira_line_members AS lm").
				Joins("JOIN terreira_lines AS l ON l.id = lm.line_id").
				Where("lm.member_id = ? AND lm.line_id = ? AND l.house_id = ?", m.ID, lineID, m.HouseID).
				Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return gorm.ErrRecordNotFound
			}
		}
		if id == 0 {
			return tx.Create(&o).Error
		}
		result := tx.Model(&models.Obligation{}).Where("id = ? AND house_id = ? AND member_id = ?", id, m.HouseID, m.ID).
			Updates(map[string]any{"line_id": o.LineID, "type": o.Type, "date": o.Date, "description": o.Description})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		o.ID = id
		return nil
	})
	return o, err
}
