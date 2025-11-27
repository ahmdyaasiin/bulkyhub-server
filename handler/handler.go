package handler

import "github.com/ahmdyaasiin/bulkyhub-server/usecase"

type Handler struct {
	usecase usecase.IUsecase
}

func New(usecase usecase.IUsecase) *Handler {

	return &Handler{
		usecase: usecase,
	}
}
