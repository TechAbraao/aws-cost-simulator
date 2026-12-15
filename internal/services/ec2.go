package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/TechAbraao/aws-cost-simulator/internal/schemas"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

func GetAWSEC2HourlyRate(client *pricing.Client, instanceType string) (float64, error) {
	output, err := client.GetProducts(context.Background(), &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonEC2"),
		Filters: []types.Filter{
			{
				Type:  types.FilterTypeTermMatch,
				Field: aws.String("instanceType"),
				Value: aws.String(instanceType),
			},
		},
		MaxResults: aws.Int32(10),
	})
	if err != nil {
		return 0, fmt.Errorf("consultar preço da AWS: %w", err)
	}

	for _, price := range output.PriceList {
		var result schemas.EC2Terms
		if err := json.Unmarshal([]byte(price), &result); err != nil {
			return 0, fmt.Errorf("interpretar preço da AWS: %w", err)
		}

		for _, term := range result.Terms.OnDemand {
			for _, dimension := range term.PriceDimensions {
				if dimension.Unit != "Hrs" {
					continue
				}

				hourlyRate, err := strconv.ParseFloat(dimension.PricePerUnit.USD, 64)
				if err != nil {
					return 0, fmt.Errorf("converter preço por hora: %w", err)
				}

				return hourlyRate, nil
			}
		}
	}

	return 0, fmt.Errorf("nenhum preço por hora encontrado para %q", instanceType)
}

func OutputAWSEC2Pricing(client *pricing.Client) {
	output, err := client.GetProducts(context.Background(), &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonEC2"),
		Filters: []types.Filter{
			{
				Type:  types.FilterTypeTermMatch,
				Field: aws.String("instanceType"),
				Value: aws.String("m5.large"),
			},
		},
		MaxResults: aws.Int32(10),
	})

	if err != nil {
		panic(err)
	}

	var result schemas.EC2Terms
	for _, price := range output.PriceList {
		err := json.Unmarshal([]byte(price), &result)
		if err != nil {
			panic(err)
		}
	}

	for termKey, term := range result.Terms.OnDemand {
		fmt.Printf("Term Key: %s\n", termKey)
		for priceDimensionKey, priceDimension := range term.PriceDimensions {
			fmt.Printf("Price Dimension Key: %s\n", priceDimensionKey)
			fmt.Printf("Unit: %s\n", priceDimension.Unit)
			fmt.Printf("Description: %s\n", priceDimension.Description)
			fmt.Printf("Price Per Unit (USD): %s\n", priceDimension.PricePerUnit.USD)
			fmt.Println("--------------------------------------------------")
		}
	}
}
