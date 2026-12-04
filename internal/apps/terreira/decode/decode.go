package decode

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
)

func Body(w http.ResponseWriter, r *http.Request, dst any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return errors.New("content type inválido")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("corpo inválido")
	}
	return nil
}

func HouseID(r *http.Request) (uint, error) {
	id, err := strconv.ParseUint(r.PathValue("houseID"), 10, 32)
	if err != nil || id == 0 {
		return 0, errors.New("id inválido")
	}
	return uint(id), nil
}
