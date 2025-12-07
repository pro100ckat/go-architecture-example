package handler

import (
	"privezu-seirvice/internal/usecase/trip"
)

type getUseCase interface {
	Get(id uint64) (trip.GetDTO, error)
}
