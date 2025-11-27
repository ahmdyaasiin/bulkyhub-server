package dto

import "github.com/google/uuid"

type Admin struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

type GetAdminParams struct {
	ID    uuid.UUID `db:"id"`
	Email string    `db:"email"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginAdminResponse struct {
	Token string `json:"token"`
	Admin Admin  `json:"admin"`
}
