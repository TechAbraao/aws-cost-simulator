package commands

import (
	"fmt"
	"github.com/TechAbraao/aws-cost-simulator/internal/provider"
	"github.com/TechAbraao/aws-cost-simulator/internal/services"
	"github.com/spf13/cobra"
	"strconv"
)

func NewEC2Command() *cobra.Command {
	return &cobra.Command{
		Use:   "ec2 <instance-type> <hours>",
		Short: "Calcula o custo de uma instância EC2",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			instanceType := args[0]

			hours, err := strconv.ParseFloat(args[1], 64)
			if err != nil || hours < 0 {
				return fmt.Errorf("horas inválidas: %q", args[1])
			}

			hourlyRate, err := services.GetAWSEC2HourlyRate(
				provider.GetPricingClient(),
				instanceType,
			)
			if err != nil {
				return err
			}
			fmt.Println()
			fmt.Println("*==================================*")
			fmt.Println("*      AWS PRICING SIMULATOR	   *")
			fmt.Println("*==================================*")
			fmt.Println()
			fmt.Printf("* Instância: %s\n", instanceType)
			fmt.Printf("* Tempo utilizado: %.2f horas\n", hours)
			fmt.Printf("* Taxa: US$ %.6f por hora\n", hourlyRate)
			fmt.Println()
			fmt.Println("--------------------------------")
			fmt.Println()
			fmt.Printf("* Custo estimado: US$ %.6f\n", hourlyRate*hours)
			fmt.Println()
			return nil
		},
	}
}

func RegisterCommands(root *cobra.Command) {
	root.AddCommand(NewEC2Command())
}
