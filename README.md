# pomodoro-cli

A CLI-based Pomodoro timer with desktop notifications. Run focus sessions with configurable durations, get break reminders, and manage everything from the terminal.

## Features

- Configurable focus / short break / long break durations
- Configurable number of cycles (default 4)
- Real-time progress bar with remaining time
- Desktop notifications and system beep at each phase transition
- Background mode: daemonizes and survives terminal close
- Graceful interruption (Ctrl+C) and cross-terminal session control

## Installation

```bash
git clone git@github.com:rtrindade93/pomodoro-cli.git
cd pomodoro-cli
go build -o pomodoro .
```

Requires Go 1.22+. The project includes a [`mise.toml`](mise.toml) for automatic Go version management — run `mise install` to pick the right version if you use [mise](https://mise.jdx.dev).

## Usage

### Start a session

```bash
pomodoro start                    # 4 cycles (25min focus / 5min short / 15min long)
pomodoro start -f 30 -s 5 -l 15  # custom durations
pomodoro start -c 3              # 3 cycles only
```

### Run in background

```bash
pomodoro start -q                # daemonizes, terminal is free
pomodoro status                  # check progress (cycle, phase, remaining time)
pomodoro stop                    # kill the background session
```

Quiet mode suppresses terminal output and runs the session as a detached background process. Desktop notifications still fire for every focus/break transition.

### Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--focus` | `-f` | 25 | Focus duration in minutes |
| `--short` | `-s` | 5 | Short break duration in minutes |
| `--long` | `-l` | 15 | Long break duration in minutes |
| `--cycles` | `-c` | 4 | Number of cycles |
| `--quiet` | `-q` | false | Suppress terminal output (background mode) |

## How it works

- A **cycle** is one focus block + one break block (short break for all but the last, which uses a long break)
- Desktop notifications are sent via D-Bus (Linux) at the start of each phase and on completion
- The background process writes a PID file to `/tmp/pomodoro.pid` and a state file to `/tmp/pomodoro.state` for the `status` and `stop` commands

## Built with opencode

This project was created using [opencode](https://opencode.ai), an interactive CLI tool for software engineering. It was the first-time use of a coding CLI tool — `pomodoro start`, `pomodoro stop`, daemonization, state tracking, and `pomodoro status` were all implemented through conversation with the opencode agent (model: deepseek-v4-flash-free).
