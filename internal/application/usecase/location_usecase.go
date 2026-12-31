package usecase

import (
	"context"
	"mascotas/internal/infrastructure/service"
)

type LocationUseCase interface {
	GetAddressFromCoords(lat, lng string) (string, error)
	GetLocationByIP(ctx context.Context, ip string) (*service.IPGeoResult, error)
}

type locationUseCase struct {
	geoProvider   service.GeocodingProvider
	ipGeoProvider service.IPGeoProvider
}

func NewLocationUseCase(geoProvider service.GeocodingProvider, ipGeoProvider service.IPGeoProvider) LocationUseCase {
	return &locationUseCase{
		geoProvider:   geoProvider,
		ipGeoProvider: ipGeoProvider,
	}
}

func (uc *locationUseCase) GetAddressFromCoords(lat, lng string) (string, error) {
	return uc.geoProvider.Reverse(lat, lng)
}

func (uc *locationUseCase) GetLocationByIP(ctx context.Context, ip string) (*service.IPGeoResult, error) {
	if uc.ipGeoProvider == nil {
		return &service.IPGeoResult{Detected: false}, nil
	}
	return uc.ipGeoProvider.LookupIP(ctx, ip)
}
