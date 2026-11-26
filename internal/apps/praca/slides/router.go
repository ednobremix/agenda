package slides

import (
	"massage-scheduler/internal/common/auth"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /praca/api/slides", HandleListSlides)
	mux.HandleFunc("GET /praca/api/slides/image", HandleGetSlideImage)
	mux.HandleFunc("POST /praca/api/slides", auth.RequireAdmin(HandleCreateSlide))
	mux.HandleFunc("DELETE /praca/api/slides", auth.RequireAdmin(HandleDeleteSlide))
}
