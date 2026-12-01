package handlers

import (
	"massage-scheduler/internal/common/auth"
	common_utils "massage-scheduler/internal/common/utils"
	"net/http"
)

func HandleMe(w http.ResponseWriter, r *http.Request) {
	user, err := auth.AuthenticateRequest(r)
	isAdmin := err == nil && user != nil && user.Role == "admin"
	common_utils.WriteJSON(w, http.StatusOK, map[string]bool{
		"is_admin": isAdmin,
	})
}
