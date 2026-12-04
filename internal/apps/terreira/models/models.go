package models

import "time"

type House struct {
	ID         uint    `json:"id" gorm:"primaryKey"`
	OwnerEmail string  `json:"-" gorm:"not null;index"`
	Name       string  `json:"name" gorm:"not null"`
	Address    string  `json:"address"`
	Code       *string `json:"code" gorm:"uniqueIndex"`
}

type Member struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	HouseID      uint   `json:"house_id" gorm:"not null;index"`
	Code         string `json:"code" gorm:"not null;uniqueIndex"`
	Name         string `json:"name" gorm:"not null"`
	Address      string `json:"address" gorm:"not null;default:''"`
	Phone        string `json:"phone" gorm:"not null;default:''"`
	BirthDate    string `json:"birth_date" gorm:"not null;default:''"`
	CPF          string `json:"cpf" gorm:"not null;default:''"`
	PasswordHash string `json:"-" gorm:"not null"`
}

type MemberSession struct {
	TokenHash string    `gorm:"primaryKey"`
	MemberID  uint      `gorm:"not null;index"`
	ExpiresAt time.Time `gorm:"not null;index"`
}

type Obligation struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	HouseID     uint   `json:"house_id" gorm:"not null;index"`
	MemberID    uint   `json:"member_id" gorm:"not null;index"`
	LineID      uint   `json:"line_id" gorm:"not null;default:0;index"`
	Type        string `json:"type" gorm:"not null;default:''"`
	Date        string `json:"date" gorm:"not null;default:''"`
	Description string `json:"observations" gorm:"not null;default:''"`
}

type Line struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	HouseID     uint   `json:"house_id" gorm:"not null;index"`
	Name        string `json:"name" gorm:"not null"`
	SubName     string `json:"sub_name" gorm:"not null;default:''"`
	MemberCount int64  `json:"member_count" gorm:"-"`
}

type LineMember struct {
	LineID   uint `json:"line_id" gorm:"primaryKey;autoIncrement:false"`
	MemberID uint `json:"member_id" gorm:"primaryKey;autoIncrement:false"`
	LineData `gorm:"embedded"`
}

type LineData struct {
	Guia1            string `json:"guia1" gorm:"not null;default:''"`
	Guia2            string `json:"guia2" gorm:"not null;default:''"`
	Cabeca           string `json:"cabeca" gorm:"not null;default:''"`
	Corpo            string `json:"corpo" gorm:"not null;default:''"`
	Passagem         string `json:"passagem" gorm:"not null;default:''"`
	Bara             string `json:"bara" gorm:"not null;default:''"`
	DataInicio       string `json:"data_inicio" gorm:"not null;default:''"`
	MaePaiSanto      string `json:"mae_pai_santo" gorm:"not null;default:''"`
	MadrinhaPadrinho string `json:"madrinha_padrinho" gorm:"not null;default:''"`
}

type Event struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	HouseID  uint      `json:"house_id" gorm:"not null;index"`
	LineID   uint      `json:"line_id" gorm:"not null;index"`
	Title    string    `json:"title" gorm:"not null"`
	StartsAt time.Time `json:"starts_at" gorm:"not null"`
}

func (House) TableName() string         { return "terreira_houses" }
func (Line) TableName() string          { return "terreira_lines" }
func (LineMember) TableName() string    { return "terreira_line_members" }
func (Event) TableName() string         { return "terreira_events" }
func (Member) TableName() string        { return "terreira_members" }
func (MemberSession) TableName() string { return "terreira_member_sessions" }
func (Obligation) TableName() string    { return "terreira_obligations" }
