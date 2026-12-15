package main

import (
	"github.com/TechAbraao/aws-cost-simulator/cmd"
	"github.com/TechAbraao/aws-cost-simulator/cmd/commands"
)

func main() {
	commands.RegisterCommands(cmd.RootCmd)
	cmd.Execute()
}
