package cmd

import (
	"github.com/TechAbraao/aws-cost-simulator/internal/aws"
)

func Init() {
	client := aws.GetPricingClient()
	
}