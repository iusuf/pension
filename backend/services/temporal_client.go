package services

import (
	"fmt"
	"pensionapp/backend/config"

	"go.temporal.io/sdk/client"
)

var temporalClient client.Client

func InitTemporalClient() error {
	c, err := client.Dial(client.Options{
		HostPort:  config.AppConfig.TemporalHostPort,
		Namespace: config.AppConfig.TemporalNamespace,
	})
	if err != nil {
		return fmt.Errorf("failed to create Temporal client: %w", err)
	}
	temporalClient = c
	return nil
}

func GetTemporalClient() client.Client {
	return temporalClient
}

func CloseTemporalClient() {
	if temporalClient != nil {
		temporalClient.Close()
	}
}
