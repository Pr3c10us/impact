package services

import (
	"github.com/Pr3c10us/impact/internals/adapters"
	"github.com/Pr3c10us/impact/internals/services/impact"
)

type Services struct {
	ImpactServices impact.Services
}

func NewServices(adapters *adapters.Adapters) *Services {
	return &Services{
		ImpactServices: impact.NewImpactService(adapters.AiImplementation),
	}
}
