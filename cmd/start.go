package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"
)

const stateFilePath = "/tmp/pomodoro.state"

type sessionState struct {
	PID                  int    `json:"pid"`
	Cycle                int    `json:"cycle"`
	TotalCycles          int    `json:"total_cycles"`
	Phase                string `json:"phase"`
	PhaseStartedAt       int64  `json:"phase_started_at"`
	PhaseDurationSeconds int    `json:"phase_duration_seconds"`
}

const pidFilePath = "/tmp/pomodoro.pid"

var (
	focusMinutes int
	shortMinutes int
	longMinutes  int
	cycles       int
	quiet        bool
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a Pomodoro session",
	Long: `Start a Pomodoro session with configurable durations and cycles.

Examples:
  pomodoro start
  pomodoro start --focus 30 --short 5 --long 15 --cycles 3
  pomodoro start -f 25 -s 5 -l 15 -c 4 --quiet`,
	Run: func(cmd *cobra.Command, args []string) {
		if cycles <= 0 {
			fmt.Println("Cycles must be a positive number")
			os.Exit(1)
		}

		if quiet && os.Getenv("_POMODORO_DAEMON") != "1" {
			daemon := exec.Command(os.Args[0], os.Args[1:]...)
			daemon.Env = append(os.Environ(), "_POMODORO_DAEMON=1")
			daemon.Stdin = nil
			daemon.Stdout = nil
			daemon.Stderr = nil
			if err := daemon.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "Error starting background session: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Pomodoro session started in background (PID: %d)\n", daemon.Process.Pid)
			os.Exit(0)
		}

		if quiet {
			devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
			if err == nil {
				os.Stdout = devNull
				os.Stderr = devNull
			}
			signal.Ignore(syscall.SIGHUP)
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigCh
			cancel()
		}()

		if err := writePIDFile(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not write PID file: %v\n", err)
		}
		defer removePIDFile()
		defer removeStateFile()

		focus := time.Duration(focusMinutes) * time.Minute
		short := time.Duration(shortMinutes) * time.Minute
		long := time.Duration(longMinutes) * time.Minute

		for i := 0; i < cycles; i++ {
			if ctx.Err() != nil {
				break
			}

			writeStateFile(sessionState{
				PID:                  os.Getpid(),
				Cycle:                i + 1,
				TotalCycles:          cycles,
				Phase:                "Focus",
				PhaseStartedAt:       time.Now().Unix(),
				PhaseDurationSeconds: int(focus.Seconds()),
			})
			notify("Pomodoro", fmt.Sprintf("Cycle %d/%d: Time to focus!", i+1, cycles))
			runTimer(ctx, fmt.Sprintf("Focus %d/%d", i+1, cycles), focus, quiet)
			if ctx.Err() != nil {
				break
			}

			var breakLabel string
			var breakDuration time.Duration
			if i == cycles-1 {
				breakLabel = "Long Break"
				breakDuration = long
			} else {
				breakLabel = "Short Break"
				breakDuration = short
			}

			writeStateFile(sessionState{
				PID:                  os.Getpid(),
				Cycle:                i + 1,
				TotalCycles:          cycles,
				Phase:                breakLabel,
				PhaseStartedAt:       time.Now().Unix(),
				PhaseDurationSeconds: int(breakDuration.Seconds()),
			})
			notify("Pomodoro", fmt.Sprintf("Cycle %d/%d: %s", i+1, cycles, breakLabel))
			runTimer(ctx, breakLabel, breakDuration, quiet)
		}

		if ctx.Err() != nil {
			fmt.Println("Interrupted.")
		} else {
			notify("Pomodoro", "All cycles complete! Great work!")
			fmt.Println("All cycles complete! Great work!")
		}
	},
}

func runTimer(ctx context.Context, label string, duration time.Duration, quiet bool) {
	start := time.Now()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			select {
			case <-ticker.C:
				elapsed := time.Since(start)
				remaining := duration - elapsed
				if remaining <= 0 {
					fmt.Printf("\033[2K\r%s: Time's up!\n", label)
					return
				}
				if !quiet {
					pct := float64(elapsed) / float64(duration)
					bar := progressBar(pct, 30)
					fmt.Printf("\033[2K\r%s %s %s left", label, bar, formatDuration(remaining))
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	<-done
}

func writePIDFile() error {
	return os.WriteFile(pidFilePath, []byte(strconv.Itoa(os.Getpid())+"\n"), 0644)
}

func removePIDFile() {
	_ = os.Remove(pidFilePath)
}

func progressBar(pct float64, width int) string {
	filled := int(pct * float64(width))
	if filled > width {
		filled = width
	}
	var sb strings.Builder
	sb.WriteByte('[')
	for i := 0; i < width; i++ {
		if i < filled {
			sb.WriteByte('=')
		} else if i == filled {
			sb.WriteByte('>')
		} else {
			sb.WriteByte(' ')
		}
	}
	sb.WriteByte(']')
	return sb.String()
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	return fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func writeStateFile(s sessionState) {
	data, err := json.Marshal(s)
	if err == nil {
		_ = os.WriteFile(stateFilePath, data, 0644)
	}
}

func removeStateFile() {
	_ = os.Remove(stateFilePath)
}

func notify(title, message string) {
	go func() {
		_ = beeep.Notify(title, message, "")
		_ = beeep.Beep(beeep.DefaultFreq, beeep.DefaultDuration)
	}()
}

func init() {
	startCmd.Flags().IntVarP(&focusMinutes, "focus", "f", 25, "Focus duration in minutes")
	startCmd.Flags().IntVarP(&shortMinutes, "short", "s", 5, "Short break duration in minutes")
	startCmd.Flags().IntVarP(&longMinutes, "long", "l", 15, "Long break duration in minutes")
	startCmd.Flags().IntVarP(&cycles, "cycles", "c", 4, "Number of cycles")
	startCmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Suppress terminal output (for background mode)")
	rootCmd.AddCommand(startCmd)
}
