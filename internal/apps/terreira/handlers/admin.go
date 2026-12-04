package handlers

import (
	"net/http"

	"massage-scheduler/internal/apps/terreira/models"
)

type adminMember struct {
	ID      uint   `json:"id"`
	HouseID uint   `json:"house_id"`
	Name    string `json:"name"`
}

type adminHouse struct {
	ID         uint          `json:"id"`
	Name       string        `json:"name"`
	OwnerEmail string        `json:"owner_email"`
	Members    []adminMember `json:"members" gorm:"-"`
}

func (h Handler) AdminHouses(w http.ResponseWriter, r *http.Request) {
	houses := make([]adminHouse, 0)
	if err := h.Service.DB.Model(&models.House{}).Select("id, name, owner_email").Order("id").Scan(&houses).Error; err != nil {
		respond(w, nil, err, false)
		return
	}
	members := make([]adminMember, 0)
	if err := h.Service.DB.Model(&models.Member{}).Select("id, house_id, name").Order("id").Scan(&members).Error; err != nil {
		respond(w, nil, err, false)
		return
	}
	byHouse := make(map[uint][]adminMember)
	for _, member := range members {
		byHouse[member.HouseID] = append(byHouse[member.HouseID], member)
	}
	for i := range houses {
		houses[i].Members = byHouse[houses[i].ID]
		if houses[i].Members == nil {
			houses[i].Members = []adminMember{}
		}
	}
	respond(w, houses, nil, false)
}
