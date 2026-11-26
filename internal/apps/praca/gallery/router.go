package gallery

import (
	"massage-scheduler/internal/common/auth"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /praca/api/gallery", HandleGetGallery)
	mux.HandleFunc("PUT /praca/api/gallery/config", auth.RequireAdmin(HandleSaveGalleryConfig))
	mux.HandleFunc("POST /praca/api/gallery/rooms", auth.RequireAdmin(HandleCreateRoom))
	mux.HandleFunc("PUT /praca/api/gallery/rooms", auth.RequireAdmin(HandleUpdateRoom))
	mux.HandleFunc("DELETE /praca/api/gallery/rooms", auth.RequireAdmin(HandleDeleteRoom))
	mux.HandleFunc("POST /praca/api/gallery/artworks", auth.RequireAdmin(HandleCreateArtwork))
	mux.HandleFunc("PUT /praca/api/gallery/artworks", auth.RequireAdmin(HandleUpdateArtwork))
	mux.HandleFunc("DELETE /praca/api/gallery/artworks", auth.RequireAdmin(HandleDeleteArtwork))
}
