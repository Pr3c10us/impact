package impact

import (
	"github.com/Pr3c10us/impact/internals/domains/ai"
	"github.com/Pr3c10us/impact/internals/services/impact/commands"
)

type Services struct {
	Commands
	Queries
}

type Commands struct {
	AddImpact *commands.AddImpact
}

type Queries struct {
}

func NewImpactService(aiImplementation ai.Interface) Services {
	return Services{
		Commands: Commands{
			AddImpact: commands.NewAddImpact(aiImplementation),
		},
		Queries: Queries{},
	}
}
