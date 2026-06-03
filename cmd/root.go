package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pomodoro",
	Short: "A CLI-based Pomodoro timer",
	Long: `A CLI-based Pomodoro timer with desktop notifications.

Complete focus sessions with configurable durations and automatic
break reminders. Supports desktop notifications via notify-send.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
