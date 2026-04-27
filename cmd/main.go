package main

import (
	"github.com/Pr3c10us/impact/internals/adapters"
	"github.com/Pr3c10us/impact/internals/ports"
	"github.com/Pr3c10us/impact/internals/services"
	"github.com/Pr3c10us/impact/packages/configs"
	"github.com/Pr3c10us/impact/packages/utils"
)

var (
	environmentVariables = configs.LoadEnvironment()
)

func main() {
	newGoogleGenAIClient := utils.NewGoogleGenAIClient(environmentVariables)

	adapterDependencies := adapters.AdapterDependencies{
		EnvironmentVariables: environmentVariables,
		GoogleGenAIClient:    newGoogleGenAIClient,
	}
	newAdapters := adapters.NewAdapters(adapterDependencies)
	newServices := services.NewServices(newAdapters)
	newPort := ports.NewPorts(newAdapters, newServices, environmentVariables)
	newPort.GinServer.Run()
}
