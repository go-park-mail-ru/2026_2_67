package usecase

import (
	"context"
	"errors"
	"image"
	"io"
	"path/filepath"
	"strings"
	"time"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	authUsecase "vibe_market/backend/services/auth/internal/auth/usecase"
	"vibe_market/backend/services/auth/internal/buyers/domain"
)

type BuyerUsecase struct {
	buyerRepo  domain.BuyerRepo
	avatarRepo domain.BuyerAvatarRepo
	userRepo   authDomain.UserRepo
}

func NewBuyerUsecase(buyerRepo domain.BuyerRepo, avatarRepo domain.BuyerAvatarRepo, userRepo authDomain.UserRepo) *BuyerUsecase {
	return &BuyerUsecase{buyerRepo, avatarRepo, userRepo}
}

type BuyerOutDTO struct {
	Name, Surname, Patronymic, Telephone, Email, BirthDate, Description, AvatarURL string
}

func str(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (u *BuyerUsecase) Buyer(ctx context.Context, userID int64) (BuyerOutDTO, error) {
	buyer, user, err := u.buyerRepo.SelectByUserIDWithUser(ctx, userID)
	if errors.Is(err, authDomain.ErrUserIDNotFound) {
		return BuyerOutDTO{}, authDomain.ErrUserIDNotFound
	}
	if err != nil {
		return BuyerOutDTO{}, err
	}
	birthDate := ""
	if buyer.BirthDate != nil {
		birthDate = buyer.BirthDate.String()
	}
	return BuyerOutDTO{Name: buyer.Name, Surname: str(buyer.Surname), Patronymic: str(buyer.Patronymic),
		Telephone: str(buyer.Telephone), Email: user.Email, BirthDate: birthDate,
		Description: str(buyer.Description), AvatarURL: str(buyer.AvatarURL)}, nil
}

type PatchBuyerAvatarInDTO struct {
	Ctx         context.Context
	SrcFileName string
	File        io.ReadSeeker
	AvatarURL   string
	Size        int64
}

type PatchBuyerInDTO struct {
	UserID                                                              int64
	Name, Surname, Patronymic, Telephone, Email, BirthDate, Description string
	AvatarURL                                                           *string
}

func (u *BuyerUsecase) PatchBuyer(dto PatchBuyerInDTO) (BuyerOutDTO, error) {
	dto.Email = strings.TrimSpace(dto.Email)
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Surname = strings.TrimSpace(dto.Surname)
	dto.Telephone = strings.TrimSpace(dto.Telephone)
	dto.Description = strings.TrimSpace(dto.Description)
	if dto.Email == "" {
		return BuyerOutDTO{}, authDomain.ErrInvalidEmail
	}
	if err := authUsecase.ValidateEmail(dto.Email); err != nil {
		return BuyerOutDTO{}, err
	}
	var birthDate *time.Time
	if dto.BirthDate != "" {
		value, err := time.Parse("2006-01-02", dto.BirthDate)
		if err != nil {
			return BuyerOutDTO{}, err
		}
		birthDate = &value
	}
	var surname, patronymic, telephone, description *string
	if dto.Surname != "" {
		surname = &dto.Surname
	}
	if dto.Patronymic != "" {
		patronymic = &dto.Patronymic
	}
	if dto.Telephone != "" {
		telephone = &dto.Telephone
	}
	if dto.Description != "" {
		description = &dto.Description
	}
	buyer := domain.Buyer{UserID: dto.UserID, Name: dto.Name, Surname: surname, Patronymic: patronymic,
		BirthDate: birthDate, Description: description, Telephone: telephone, AvatarURL: dto.AvatarURL}
	if buyer.AvatarURL != nil && !strings.HasPrefix(*buyer.AvatarURL, "/") {
		avatarURL := "/" + *buyer.AvatarURL
		buyer.AvatarURL = &avatarURL
	}
	current, _, err := u.buyerRepo.SelectByUserIDWithUser(context.Background(), dto.UserID)
	if err != nil {
		return BuyerOutDTO{}, err
	}
	if dto.AvatarURL == nil {
		buyer.AvatarURL = current.AvatarURL
	}
	ctx, err := u.userRepo.BeginTx()
	if err != nil {
		return BuyerOutDTO{}, err
	}
	defer u.userRepo.RollbackTx(ctx)
	if err := u.userRepo.UpdateEmailByUserIDTx(ctx, dto.Email, dto.UserID); err != nil {
		return BuyerOutDTO{}, err
	}
	if err := u.buyerRepo.UpdateTx(ctx, buyer); err != nil {
		return BuyerOutDTO{}, err
	}
	u.userRepo.CommitTx(ctx)
	return u.Buyer(context.Background(), dto.UserID)
}

func (u *BuyerUsecase) PatchBuyerAvatar(dto PatchBuyerAvatarInDTO) error {
	if dto.File == nil {
		return nil
	}
	dto.SrcFileName = filepath.Base(dto.SrcFileName)
	if dto.SrcFileName == "." || dto.SrcFileName == "" || strings.Contains(dto.SrcFileName, "\\") {
		return domain.ErrAvatarNameInvalid
	}
	extension := strings.ToLower(filepath.Ext(dto.SrcFileName))
	formats := map[string]string{".jpg": "jpeg", ".jpeg": "jpeg", ".png": "png", ".gif": "gif"}
	expectedFormat, ok := formats[extension]
	if !ok {
		return domain.ErrAvatarNameInvalid
	}
	config, format, err := image.DecodeConfig(dto.File)
	if err != nil || format != expectedFormat || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return domain.ErrAvatarFormatInvalid
	}
	if _, err := dto.File.Seek(0, io.SeekStart); err != nil {
		return domain.ErrAvatarFormatInvalid
	}
	if _, format, err = image.Decode(dto.File); err != nil || format != expectedFormat {
		return domain.ErrAvatarFormatInvalid
	}
	if _, err := dto.File.Seek(0, io.SeekStart); err != nil {
		return domain.ErrAvatarFormatInvalid
	}
	key := strings.TrimPrefix(dto.AvatarURL, "/"+u.avatarRepo.Bucket()+"/")
	return u.avatarRepo.Put(dto.Ctx, key, dto.File, dto.Size, "image/"+format)
}
