package delivery

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"mime"
	"net/http"
	"strconv"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/middleware"
	"vibe_market/backend/services/auth/internal/buyers/domain"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
)

//easyjson:json
type buyerResponse struct {
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	Patronymic  string `json:"patronymic"`
	Telephone   string `json:"telephone"`
	Email       string `json:"email"`
	BirthDate   string `json:"birthDate"`
	Description string `json:"description"`
	AvatarURL   string `json:"avatarUrl"`
}

func (h *BuyersHandler) Buyer(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	accessToken, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if accessToken == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if accessToken.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	out, err := h.usecase.Buyer(r.Context(), userID)
	if errors.Is(err, authDomain.ErrUserIDNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(buyerResponse{Name: out.Name, Surname: out.Surname, Patronymic: out.Patronymic,
		Telephone: out.Telephone, Email: out.Email, BirthDate: out.BirthDate, Description: out.Description, AvatarURL: out.AvatarURL})
}

const maxAvatarSize = 16 << 20
const maxBodySize = maxAvatarSize + 1<<20

//easyjson:json
type errorPatchBuyerResponse struct {
	NameErrMessage        string `json:"nameErrMessage"`
	SurnameErrMessage     string `json:"surnameErrMessage"`
	PatronymicErrMessage  string `json:"patronymicErrMessage"`
	TelephoneErrMessage   string `json:"telephoneErrMessage"`
	EmailErrMessage       string `json:"emailErrMessage"`
	BirthDateErrMessage   string `json:"birthDateErrMessage"`
	DescriptionErrMessage string `json:"descriptionErrMessage"`
	AvatarErrMessage      string `json:"avatarErrMessage"`
}

func generatePictureName() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func getAvatarURL(repo domain.BuyerAvatarRepo, userID int64, fileName string) string {
	return fmt.Sprintf("/%s/buyers/%d/avatars/%s", repo.Bucket(), userID, fileName)
}

func writePatchError(w http.ResponseWriter, encoder *json.Encoder, out errorPatchBuyerResponse) {
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = encoder.Encode(out)
}

func (h *BuyersHandler) PatchBuyer(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	accessToken, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if accessToken == nil || accessToken.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	encoder := json.NewEncoder(w)
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err = r.ParseMultipartForm(maxAvatarSize); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writePatchError(w, encoder, errorPatchBuyerResponse{AvatarErrMessage: fmt.Sprintf("Слишком большой файл. Допустимый размер: %d", maxAvatarSize)})
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("avatar")
	if err != nil {
		if !errors.Is(err, http.ErrMissingFile) {
			writePatchError(w, encoder, errorPatchBuyerResponse{AvatarErrMessage: "Некорректная аватарка"})
			return
		}
	}
	var avatarURL *string
	if file != nil {
		defer file.Close()
		if header.Size > maxAvatarSize {
			writePatchError(w, encoder, errorPatchBuyerResponse{AvatarErrMessage: fmt.Sprintf("Слишком большой файл. Допустимый размер: %d", maxAvatarSize)})
			return
		}
		fileName := generatePictureName()
		if fileName == "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		value := getAvatarURL(h.avatarRepo, userID, fileName)
		avatarURL = &value
		err = h.usecase.PatchBuyerAvatar(usecase.PatchBuyerAvatarInDTO{Ctx: r.Context(), SrcFileName: header.Filename, File: file, AvatarURL: value, Size: header.Size})
		if errors.Is(err, domain.ErrAvatarNameInvalid) || errors.Is(err, domain.ErrAvatarFormatInvalid) {
			writePatchError(w, encoder, errorPatchBuyerResponse{AvatarErrMessage: err.Error()})
			return
		}
		if err != nil {
			logger.Error(err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	out, err := h.usecase.PatchBuyer(usecase.PatchBuyerInDTO{UserID: userID, Name: r.FormValue("name"), Surname: r.FormValue("surname"),
		Patronymic: r.FormValue("patronymic"), Telephone: r.FormValue("telephone"), Email: r.FormValue("email"),
		BirthDate: r.FormValue("birthDate"), Description: r.FormValue("description"), AvatarURL: avatarURL})
	if err != nil {
		if errors.Is(err, authDomain.ErrUserIDNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if errors.Is(err, authDomain.ErrEmailAlreadyExists) {
			writePatchError(w, encoder, errorPatchBuyerResponse{EmailErrMessage: err.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = encoder.Encode(buyerResponse{Name: out.Name, Surname: out.Surname, Patronymic: out.Patronymic, Telephone: out.Telephone,
		Email: out.Email, BirthDate: out.BirthDate, Description: out.Description, AvatarURL: out.AvatarURL})
}
