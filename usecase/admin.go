package usecase

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"golang.org/x/crypto/bcrypt"
)

func (u *Usecase) LoginAdmin(ctx context.Context, req dto.LoginRequest) (*dto.LoginAdminResponse, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	params := dto.GetAdminParams{
		Email: req.Email,
	}

	_admin, err := u.r.GetAdmin(ctx, tx.E, params)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(_admin.Password), []byte(req.Password)); err != nil {
		return nil, err
	}

	accessToken, err := u.jwt.Encode(_admin.Id, _admin.Email, "admin")
	if err != nil {
		return nil, err
	}

	return &dto.LoginAdminResponse{
		Token: accessToken,
		Admin: dto.Admin{
			ID:    _admin.Id,
			Email: _admin.Email,
		},
	}, nil
}
