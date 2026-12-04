package services

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"massage-scheduler/internal/apps/terreira/models"
)

func (s Service) lineOwned(db *gorm.DB, email string, houseID, lineID uint) error {
	if err := s.owned(db, email, houseID); err != nil {
		return err
	}
	var line models.Line
	return db.Where("id = ? AND house_id = ?", lineID, houseID).First(&line).Error
}

func (s Service) lockOwnedLine(db *gorm.DB, email string, houseID, lineID uint) error {
	if err := s.owned(db, email, houseID); err != nil {
		return err
	}
	var line models.Line
	return db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND house_id = ?", lineID, houseID).First(&line).Error
}

func (s Service) LineMembers(email string, houseID, lineID uint) ([]models.Member, error) {
	if err := s.lineOwned(s.DB, email, houseID, lineID); err != nil {
		return nil, err
	}
	items := []models.Member{}
	err := s.DB.Model(&models.Member{}).Joins("JOIN terreira_line_members AS lm ON lm.member_id = terreira_members.id").
		Where("lm.line_id = ? AND terreira_members.house_id = ?", lineID, houseID).
		Order("terreira_members.id").Find(&items).Error
	return items, err
}

func (s Service) SetLineMember(email string, houseID, lineID, memberID uint, present bool) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.lockOwnedLine(tx, email, houseID, lineID); err != nil {
			return err
		}
		var member models.Member
		if err := tx.Where("id = ? AND house_id = ?", memberID, houseID).First(&member).Error; err != nil {
			return err
		}
		link := models.LineMember{LineID: lineID, MemberID: memberID}
		if present {
			return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error
		}
		return tx.Where("line_id = ? AND member_id = ?", lineID, memberID).Delete(&models.LineMember{}).Error
	})
}

type MemberLine struct {
	models.LineMember
	LineName string `json:"line_name"`
}

func (s Service) memberLines(houseID, memberID uint) *gorm.DB {
	return s.DB.Table("terreira_line_members AS lm").
		Select("lm.*, terreira_lines.name AS line_name").
		Joins("JOIN terreira_lines ON terreira_lines.id = lm.line_id").
		Joins("JOIN terreira_members ON terreira_members.id = lm.member_id").
		Where("terreira_lines.house_id = ? AND terreira_members.house_id = ? AND lm.member_id = ?", houseID, houseID, memberID)
}

func (s Service) MemberLines(houseID, memberID uint) ([]MemberLine, error) {
	items := []MemberLine{}
	err := s.memberLines(houseID, memberID).Order("lm.line_id").Scan(&items).Error
	return items, err
}

func (s Service) MemberLine(houseID, memberID, lineID uint, data *models.LineData) (MemberLine, error) {
	var item MemberLine
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		query := (Service{DB: tx}).memberLines(houseID, memberID).Where("lm.line_id = ?", lineID)
		result := query.Scan(&item)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if data != nil {
			result = tx.Model(&models.LineMember{}).Where("line_id = ? AND member_id = ?", lineID, memberID).Select("guia1", "guia2", "cabeca", "corpo", "passagem", "bara", "data_inicio", "mae_pai_santo", "madrinha_padrinho").Updates(data)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			item.LineData = *data
		}
		return nil
	})
	return item, err
}

func (s Service) OwnerMemberLine(email string, houseID, memberID, lineID uint, data *models.LineData) (MemberLine, error) {
	if err := s.owned(s.DB, email, houseID); err != nil {
		return MemberLine{}, err
	}
	return s.MemberLine(houseID, memberID, lineID, data)
}
