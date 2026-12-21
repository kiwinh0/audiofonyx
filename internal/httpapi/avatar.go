package httpapi

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"

	"github.com/kiwinho/audiofonyx/internal/auth"
)

const (
	maxAvatarBytes      = 2 << 20
	maxAvatarSide       = 2048
	maxStoredAvatarSide = 256
)

func (a *api) userAvatar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	user, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		data, err := a.auth.Avatar(r.Context(), user.ID)
		if errors.Is(err, auth.ErrNotFound) {
			writeError(w, http.StatusNotFound, "avatar_not_found", "este usuario no tiene una foto de perfil")
			return
		}
		if err != nil {
			a.internalError(w, r, "read avatar", err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	case http.MethodPut:
		a.setUserAvatar(w, r, user.ID)
	case http.MethodDelete:
		if err := a.auth.DeleteAvatar(r.Context(), user.ID); err != nil {
			a.internalError(w, r, "delete avatar", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *api) setUserAvatar(w http.ResponseWriter, r *http.Request, userID string) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (mediaType != "image/png" && mediaType != "image/jpeg") {
		writeError(w, http.StatusUnsupportedMediaType, "avatar_format", "elige una imagen PNG o JPEG")
		return
	}
	input, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAvatarBytes))
	if err != nil {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			writeError(w, http.StatusRequestEntityTooLarge, "avatar_too_large", "la imagen no puede superar los 2 MB")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_avatar", "no se pudo leer la imagen")
		return
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(input))
	if err != nil || "image/"+format != mediaType {
		writeError(w, http.StatusBadRequest, "invalid_avatar", "el archivo no es una imagen PNG o JPEG válida")
		return
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxAvatarSide || cfg.Height > maxAvatarSide {
		writeError(w, http.StatusBadRequest, "avatar_dimensions", "la imagen no puede superar los 2048 × 2048 píxeles")
		return
	}
	original, decodedFormat, err := image.Decode(bytes.NewReader(input))
	if err != nil || decodedFormat != format || original.Bounds().Dx() != cfg.Width || original.Bounds().Dy() != cfg.Height {
		writeError(w, http.StatusBadRequest, "invalid_avatar", "no se pudo abrir la imagen")
		return
	}
	var output bytes.Buffer
	if err = png.Encode(&output, resizeAvatar(original)); err != nil {
		a.internalError(w, r, "encode avatar", err)
		return
	}
	if err = a.auth.SetAvatar(r.Context(), userID, output.Bytes()); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "inicia sesión para continuar")
			return
		}
		a.internalError(w, r, "save avatar", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func resizeAvatar(src image.Image) image.Image {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	longest := max(width, height)
	if longest <= maxStoredAvatarSide {
		return src
	}
	targetW, targetH := max(1, width*maxStoredAvatarSide/longest), max(1, height*maxStoredAvatarSide/longest)
	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	for y := range targetH {
		for x := range targetW {
			dst.Set(x, y, src.At(bounds.Min.X+(2*x+1)*width/(2*targetW), bounds.Min.Y+(2*y+1)*height/(2*targetH)))
		}
	}
	return dst
}
