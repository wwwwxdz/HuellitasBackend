package usecase

import (
	"mascotas/internal/infrastructure/service"
)

type LocationUseCase interface {
	GetAddressFromCoords(lat, lng string) (string, error)
}

type locationUseCase struct {
	geoProvider service.GeocodingProvider
}

func NewLocationUseCase(geoProvider service.GeocodingProvider) LocationUseCase {
	return &locationUseCase{geoProvider: geoProvider}
}

func (uc *locationUseCase) GetAddressFromCoords(lat, lng string) (string, error) {
	// Aquí podrías añadir lógica de negocio, como guardar en caché en Redis
	// o filtrar direcciones prohibidas, etc.
	return uc.geoProvider.Reverse(lat, lng)
}
