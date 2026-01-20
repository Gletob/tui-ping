# tui-ping

A vibe coded TUI (Terminal User Interface) ping application that monitors multiple hosts simultaneously.
<img width="1463" height="277" alt="image" src="https://github.com/user-attachments/assets/8428103f-7b93-4cef-ba02-a64f819fca0c" />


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

**Note:** This application requires root/sudo privileges to send ICMP packets.

```bash
sudo tuiping <host1> [host2] [host3] ...
```

### Examples

Monitor a single host:
```bash
sudo tuiping 8.8.8.8
```

Monitor multiple hosts:
```bash
sudo tuiping 8.8.8.8 1.1.1.1 google.com
```

Monitor specific IP addresses:
```bash
sudo tuiping 10.250.0.1 10.250.3.4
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

This application requires root/sudo privileges to send raw ICMP packets. The application uses privileged ICMP ping mode.

To run without sudo every time, you can set the CAP_NET_RAW capability on the binary:

```bash
sudo setcap cap_net_raw+ep /path/to/tuiping
```

After setting capabilities, you can run the application without sudo:

```bash
./tuiping 8.8.8.8 1.1.1.1
```

## License

This project is open source and available under the MIT License.

