package services

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"massage-scheduler/internal/apps/terreira/models"
)

func (s Service) OwnerMembers(email string, houseID uint) ([]models.Member, error) {
	if err := s.owned(s.DB, email, houseID); err != nil {
		return nil, err
	}
	items := []models.Member{}
	err := s.DB.Where("house_id = ?", houseID).Order("id").Find(&items).Error
	return items, err
}

func (s Service) OwnerObligations(email string, houseID, memberID uint) ([]models.Obligation, error) {
	if err := s.owned(s.DB, email, houseID); err != nil {
		return nil, err
	}
	var m models.Member
	if err := s.DB.Where("id = ? AND house_id = ?", memberID, houseID).First(&m).Error; err != nil {
		return nil, err
	}
	return s.Obligations(m)
}

func (s Service) OwnerSaveObligation(email string, houseID, memberID uint, obligation models.Obligation) (models.Obligation, error) {
	obligation.HouseID, obligation.MemberID = houseID, memberID
	obligation.Type = strings.TrimSpace(obligation.Type)
	obligation.Description = strings.TrimSpace(obligation.Description)
	if err := validateObligation(obligation.Type, obligation.Date, obligation.Description); err != nil {
		return models.Obligation{}, err
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.owned(tx, email, houseID); err != nil {
			return err
		}
		var member models.Member
		if err := tx.Where("id = ? AND house_id = ?", memberID, houseID).First(&member).Error; err != nil {
			return err
		}
		var current models.Obligation
		if err := tx.Where("id = ? AND house_id = ? AND member_id = ?", obligation.ID, houseID, memberID).First(&current).Error; err != nil {
			return err
		}
		if obligation.LineID != 0 {
			var count int64
			if err := tx.Table("terreira_line_members AS lm").
				Joins("JOIN terreira_lines AS l ON l.id = lm.line_id").
				Where("lm.member_id = ? AND lm.line_id = ? AND l.house_id = ?", memberID, obligation.LineID, houseID).
				Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return gorm.ErrRecordNotFound
			}
		}
		result := tx.Model(&current).Updates(map[string]any{
			"line_id": obligation.LineID, "type": obligation.Type,
			"date": obligation.Date, "description": obligation.Description,
		})
		if result.Error != nil {
			return result.Error
		}
		return tx.First(&obligation, current.ID).Error
	})
	return obligation, err
}

func (s Service) OwnerEdit(email string, houseID, id, obligationID uint, kind string, name, password string, event models.Event, address *string, subNames ...*string) (any, error) {
	var out any
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.owned(tx, email, houseID); err != nil {
			return err
		}
		switch kind {
		case "house":
			if !validName(name) {
				return ErrInvalid
			}
			var item models.House
			if err := tx.First(&item, houseID).Error; err != nil {
				return err
			}
			item.Name = strings.TrimSpace(name)
			updates := map[string]any{"name": item.Name}
			if address != nil {
				item.Address = strings.TrimSpace(*address)
				if len([]rune(item.Address)) > 500 {
					return ErrInvalid
				}
				updates["address"] = item.Address
			}
			out = item
			return tx.Model(&item).Updates(updates).Error
		case "line":
			if !validName(name) || len(subNames) > 1 || (len(subNames) == 1 && subNames[0] != nil && len(*subNames[0]) > 200) {
				return ErrInvalid
			}
			var item models.Line
			if err := tx.Where("id = ? AND house_id = ?", id, houseID).First(&item).Error; err != nil {
				return err
			}
			item.Name = strings.TrimSpace(name)
			updates := map[string]any{"name": item.Name}
			if len(subNames) == 1 && subNames[0] != nil {
				item.SubName = strings.TrimSpace(*subNames[0])
				updates["sub_name"] = item.SubName
			}
			out = item
			return tx.Model(&item).Updates(updates).Error
		case "event":
			if !validName(event.Title) || event.StartsAt.IsZero() || event.LineID == 0 {
				return ErrInvalid
			}
			var item models.Event
			if err := tx.Where("id = ? AND house_id = ?", id, houseID).First(&item).Error; err != nil {
				return err
			}
			var line models.Line
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND house_id = ?", event.LineID, houseID).First(&line).Error; err != nil {
				return err
			}
			item.LineID, item.Title, item.StartsAt = event.LineID, strings.TrimSpace(event.Title), event.StartsAt
			out = item
			return tx.Model(&item).Updates(map[string]any{"line_id": item.LineID, "title": item.Title, "starts_at": item.StartsAt}).Error
		case "member":
			if !validName(name) || (password != "" && (len(password) < 8 || len(password) > 72)) {
				return ErrInvalid
			}
			var item models.Member
			if err := tx.Where("id = ? AND house_id = ?", id, houseID).First(&item).Error; err != nil {
				return err
			}
			updates := map[string]any{"name": strings.TrimSpace(name)}
			item.Name = strings.TrimSpace(name)
			if password != "" {
				hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
				if err != nil {
					return err
				}
				updates["password_hash"] = string(hash)
				if err := tx.Where("member_id = ?", id).Delete(&models.MemberSession{}).Error; err != nil {
					return err
				}
			}
			out = item
			return tx.Model(&item).Updates(updates).Error
		case "obligation":
			if !validName(name) {
				return ErrInvalid
			}
			var item models.Obligation
			if err := tx.Where("id = ? AND house_id = ? AND member_id = ?", obligationID, houseID, id).First(&item).Error; err != nil {
				return err
			}
			item.Description = strings.TrimSpace(name)
			out = item
			return tx.Model(&item).Update("description", item.Description).Error
		}
		return ErrInvalid
	})
	return out, err
}
