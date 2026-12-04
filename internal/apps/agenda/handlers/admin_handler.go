package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"massage-scheduler/internal/apps/agenda/models"
	"massage-scheduler/internal/apps/agenda/services"
	terreiramodels "massage-scheduler/internal/apps/terreira/models"
	terreiraservices "massage-scheduler/internal/apps/terreira/services"
	"massage-scheduler/internal/common/auth"
	"massage-scheduler/internal/common/models"
	"net/http"
	"net/mail"
	"strings"

	"gorm.io/gorm"
)

func HandleCreateTerreiraHouse(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		http.Error(w, "Conteúdo deve ser JSON", http.StatusUnsupportedMediaType)
		return
	}
	var input struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
		http.Error(w, "Dados inválidos", http.StatusBadRequest)
		return
	}
	email, name := strings.ToLower(strings.TrimSpace(input.Email)), strings.TrimSpace(input.Name)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || name == "" || len(name) > 200 {
		http.Error(w, "Informe um e-mail e nome da casa válidos", http.StatusBadRequest)
		return
	}
	err = common_models.GORM.Transaction(func(tx *gorm.DB) error {
		var user common_models.User
		err := tx.Where("lower(email) = ?", email).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			var pendingID [16]byte
			if _, err := rand.Read(pendingID[:]); err != nil {
				return err
			}
			user = common_models.User{Email: email, Username: email, Name: email, GoogleID: "pending:" + hex.EncodeToString(pendingID[:]), Role: "user", HasTerreira: true}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if err := tx.Model(&user).Update("has_terreira", true).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&terreiramodels.House{}).Where("owner_email = ? AND lower(name) = ?", user.Email, strings.ToLower(name)).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("casa já cadastrada para este e-mail")
		}
		_, err = (terreiraservices.Service{DB: tx}).CreateHouse(user.Email, name)
		return err
	})
	if err != nil {
		if err.Error() == "casa já cadastrada para este e-mail" {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "Não foi possível cadastrar a casa", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func HandleAdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := services.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func HandleUpdateUserAccess(w http.ResponseWriter, r *http.Request) {
	var req models.UpdateUserAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := services.UpdateUserAccess(req.Email, req.HasAgenda, req.HasFinanceiro, req.HasEstoque, req.HasTerreira); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func HandleGetPayments(w http.ResponseWriter, r *http.Request) {
	payments, err := services.GetPayments()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}

func HandleCreatePayment(w http.ResponseWriter, r *http.Request) {
	var payment common_models.UserPayment
	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		http.Error(w, "Erro ao decodificar JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := services.CreatePayment(&payment); err != nil {
		if err.Error() == "ID de usuário inválido" {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, "Erro ao salvar no banco: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func HandleUpdatePayment(w http.ResponseWriter, r *http.Request) {
	var req models.UpdatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := services.UpdatePaymentStatus(req.ID, req.Status); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func HandleUpdateUserPermission(w http.ResponseWriter, r *http.Request) {
	var req models.UpdateUserPermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := services.UpdateUserPermission(req.Email, req.MaxProfessionals, req.FreeScheduling); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Não autenticado", http.StatusUnauthorized)
		return
	}
	email := r.URL.Query().Get("email")

	if err := services.DeleteUser(email, currentUser.Email); err != nil {
		if err.Error() == "email missing" ||
			err.Error() == "não é possível excluir o administrador padrão" ||
			err.Error() == "você não pode excluir a sua própria conta através do painel administrativo" {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, "Erro ao excluir usuário e seus dados: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}
