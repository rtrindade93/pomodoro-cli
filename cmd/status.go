package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of a running Pomodoro session",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile(pidFilePath)
		if err != nil {
			fmt.Println("No active Pomodoro session.")
			return
		}

		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			fmt.Println("No active Pomodoro session.")
			return
		}

		proc, err := os.FindProcess(pid)
		if err != nil {
			fmt.Println("No active Pomodoro session.")
			return
		}
		if err := proc.Signal(syscall.Signal(0)); err != nil {
			_ = os.Remove(pidFilePath)
			fmt.Println("No active Pomodoro session.")
			return
		}

		stateData, err := os.ReadFile(stateFilePath)
		if err != nil {
			fmt.Printf("Session running (PID: %d) but no state file found.\n", pid)
			return
		}

		var state sessionState
		if err := json.Unmarshal(stateData, &state); err != nil {
			fmt.Printf("Session running (PID: %d) but state is corrupted.\n", pid)
			return
		}

		now := time.Now().Unix()
		elapsed := now - state.PhaseStartedAt
		remaining := state.PhaseDurationSeconds - int(elapsed)
		if remaining < 0 {
			remaining = 0
		}

		fmt.Printf("Cycle: %d/%d\n", state.Cycle, state.TotalCycles)
		fmt.Printf("Phase: %s\n", state.Phase)
		fmt.Printf("Time remaining: %d:%02d\n", remaining/60, remaining%60)
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
