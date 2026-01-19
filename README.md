# tui-ping

A TUI (Terminal User Interface) ping application that monitors multiple hosts simultaneously.

## Features

- Monitor multiple hosts at once
- Real-time ping statistics
- Color-coded status (Green for UP, Red for DOWN)
- Displays comprehensive ping statistics:
  - Packets sent/received
  - Packet loss percentage
  - Last, Average, Min, and Max RTT (Round Trip Time)
- Continuous monitoring with automatic updates
- Clean and simple TUI interface

## Installation

### Prerequisites

- Go 1.18 or later
- Linux operating system (uses ICMP ping)

### Build from source

```bash
git clone https://github.com/Gletob/tui-ping.git
cd tui-ping
go build -o tuiping .
```

You can then move the binary to a directory in your PATH:

```bash
sudo mv tuiping /usr/local/bin/
```

## Usage

```bash
tuiping <host1> [host2] [host3] ...
```

### Examples

Monitor a single host:
```bash
tuiping 8.8.8.8
```

Monitor multiple hosts:
```bash
tuiping 8.8.8.8 1.1.1.1 google.com
```

Monitor specific IP addresses:
```bash
tuiping 10.250.0.1 10.250.3.4
```

### Controls

- Press `q`, `Ctrl+C`, or `Esc` to quit the application

## How it works

The application uses:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) for styling
- [Bubbles](https://github.com/charmbracelet/bubbles) for TUI components (table)
- [pro-bing](https://github.com/prometheus-community/pro-bing) for ICMP ping functionality

Each host is pinged continuously (once per second), and the statistics are updated in real-time in the terminal interface.

## Permissions

Note: On Linux, this application uses unprivileged UDP pings. If you encounter permission issues, you may need to run the application with appropriate network capabilities or as root.

## License

This project is open source and available under the MIT License.

