package cmd

import (
	"github.com/TechAbraao/aws-cost-simulator/internal/provider"
	"github.com/TechAbraao/aws-cost-simulator/internal/services"
)

func Init() {
	client := provider.GetPricingClient()
	services.OutputAWSEC2Pricing(client)
}