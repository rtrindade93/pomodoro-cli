package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop a running Pomodoro session",
	Long: `Stop a running Pomodoro session by sending a termination signal
to the process identified in the PID file.`,
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile(pidFilePath)
		if err != nil {
			fmt.Println("No running Pomodoro session found.")
			os.Exit(1)
		}

		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			fmt.Println("Invalid PID file.")
			os.Exit(1)
		}

		proc, err := os.FindProcess(pid)
		if err != nil {
			fmt.Println("No running Pomodoro session found.")
			_ = os.Remove(pidFilePath)
			os.Exit(1)
		}

		if err := proc.Signal(syscall.SIGTERM); err != nil {
			fmt.Printf("Failed to stop session (PID %d): %v\n", pid, err)
			os.Exit(1)
		}

		_ = os.Remove(pidFilePath)
		fmt.Printf("Stopped Pomodoro session (PID %d).\n", pid)
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
