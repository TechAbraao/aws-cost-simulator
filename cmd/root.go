package cmd

import (
    "fmt"
    "os"
    "github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
    Use:   "aws-cost",
    Short: "AWS Cost Simulator",
}

func Execute() {
    if err := RootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}