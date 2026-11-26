package routers

import (
	"massage-scheduler/internal/apps/praca/gallery"
	"massage-scheduler/internal/apps/praca/handlers"
	"massage-scheduler/internal/apps/praca/slides"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /praca/api/me", handlers.HandleMe)
	slides.RegisterRoutes(mux)
	gallery.RegisterRoutes(mux)
}
