package main

import (
	"fmt"
	"net"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	probing "github.com/prometheus-community/pro-bing"
)

const (
	// Ping configuration constants
	pingInterval      = time.Second      // How often to send pings
	downThreshold     = 3 * time.Second  // Time without response to mark as DOWN
	tableUpdateRate   = time.Second      // How often to refresh the UI
)

// HostStats tracks statistics for a single host
type HostStats struct {
	Host         string
	Status       string
	PacketsSent  int
	PacketsRecv  int
	PacketLoss   float64
	MinRtt       time.Duration
	MaxRtt       time.Duration
	AvgRtt       time.Duration
	LastRtt      time.Duration
	LastUpdate   time.Time
	mu           sync.RWMutex
}

// Model represents the TUI application state
type model struct {
	hosts      []*HostStats
	table      table.Model
	quitting   bool
}

type tickMsg time.Time

// pingUpdate contains ping results for a host
type pingUpdate struct {
	host        string
	status      string
	packetsSent int
	packetsRecv int
	packetLoss  float64
	minRtt      time.Duration
	maxRtt      time.Duration
	avgRtt      time.Duration
	lastRtt     time.Duration
}

func tickCmd() tea.Cmd {
	return tea.Tick(tableUpdateRate, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel(hosts []string) model {
	// Create host stats
	hostStats := make([]*HostStats, len(hosts))
	for i, host := range hosts {
		hostStats[i] = &HostStats{
			Host:       host,
			Status:     "UNKNOWN",
			LastUpdate: time.Now(),
		}
	}

	// Create table columns
	columns := []table.Column{
		{Title: "Host", Width: 25},
		{Title: "Status", Width: 15},
		{Title: "Sent", Width: 6},
		{Title: "Recv", Width: 6},
		{Title: "Loss%", Width: 7},
		{Title: "Last", Width: 10},
		{Title: "Avg", Width: 10},
		{Title: "Min", Width: 10},
		{Title: "Max", Width: 10},
	}

	rows := make([]table.Row, len(hostStats))
	for i, hs := range hostStats {
		rows[i] = table.Row{
			hs.Host,
			hs.Status,
			"0",
			"0",
			"0.0",
			"N/A",
			"N/A",
			"N/A",
			"N/A",
		}
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(false),
		table.WithHeight(len(rows)+1),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	// Remove selection highlighting since this is a non-interactive display
	// Set Selected to Cell style and remove any padding
	s.Selected = s.Cell.UnsetPaddingLeft().UnsetPaddingRight()
	t.SetStyles(s)
	
	// Set cursor to -1 to prevent cursor indicator from rendering
	t.SetCursor(-1)

	return model{
		hosts: hostStats,
		table: t,
	}
}

func (m model) Init() tea.Cmd {
	// Start tick timer
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
		
	case tickMsg:
		// Update table with current stats
		m.updateTable()
		return m, tickCmd()
		
	case pingUpdate:
		// Update host stats
		for _, hs := range m.hosts {
			if hs.Host == msg.host {
				hs.mu.Lock()
				hs.Status = msg.status
				hs.PacketsSent = msg.packetsSent
				hs.PacketsRecv = msg.packetsRecv
				hs.PacketLoss = msg.packetLoss
				hs.MinRtt = msg.minRtt
				hs.MaxRtt = msg.maxRtt
				hs.AvgRtt = msg.avgRtt
				hs.LastRtt = msg.lastRtt
				hs.LastUpdate = time.Now()
				hs.mu.Unlock()
				break
			}
		}
		m.updateTable()
		return m, nil
	}
	
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// styleStatus applies appropriate styling to a status string
func styleStatus(status string) string {
	switch status {
	case "UP":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true).Render("UP")
	case "DOWN":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true).Render("DOWN")
	case "ERROR":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render("ERROR")
	default:
		return status
	}
}

func (m *model) updateTable() {
	rows := make([]table.Row, len(m.hosts))
	
	for i, hs := range m.hosts {
		hs.mu.RLock()
		
		// Color the status
		coloredStatus := styleStatus(hs.Status)
		
		sent := fmt.Sprintf("%d", hs.PacketsSent)
		recv := fmt.Sprintf("%d", hs.PacketsRecv)
		loss := fmt.Sprintf("%.1f", hs.PacketLoss)
		
		lastRtt := "N/A"
		if hs.LastRtt > 0 {
			lastRtt = fmt.Sprintf("%.2fms", float64(hs.LastRtt.Microseconds())/1000.0)
		}
		
		avgRtt := "N/A"
		if hs.AvgRtt > 0 {
			avgRtt = fmt.Sprintf("%.2fms", float64(hs.AvgRtt.Microseconds())/1000.0)
		}
		
		minRtt := "N/A"
		if hs.MinRtt > 0 {
			minRtt = fmt.Sprintf("%.2fms", float64(hs.MinRtt.Microseconds())/1000.0)
		}
		
		maxRtt := "N/A"
		if hs.MaxRtt > 0 {
			maxRtt = fmt.Sprintf("%.2fms", float64(hs.MaxRtt.Microseconds())/1000.0)
		}
		
		rows[i] = table.Row{
			hs.Host,
			coloredStatus,
			sent,
			recv,
			loss,
			lastRtt,
			avgRtt,
			minRtt,
			maxRtt,
		}
		
		hs.mu.RUnlock()
	}
	
	m.table.SetRows(rows)
}

func (m model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}
	
	var s string
	s += lipgloss.NewStyle().Bold(true).Render("TUI Ping Monitor") + "\n\n"
	
	s += m.table.View() + "\n\n"
	s += lipgloss.NewStyle().Faint(true).Render("Press 'q' or Ctrl+C to quit") + "\n"
	
	return s
}

// Background ping updater
func pingUpdater(host string, program *tea.Program) {
	// Suppress stderr output from the pro-bing library to prevent FATAL error messages
	// from disrupting the TUI on unreachable hosts
	stderrFile, err := os.Open(os.DevNull)
	if err == nil {
		oldStderr := os.Stderr
		os.Stderr = stderrFile
		defer func() {
			os.Stderr = oldStderr
			stderrFile.Close()
		}()
	}

	pinger, err := probing.NewPinger(host)
	if err != nil {
		program.Send(pingUpdate{
			host:   host,
			status: "ERROR",
		})
		return
	}
	
	pinger.SetPrivileged(true)
	pinger.Count = -1
	pinger.Interval = pingInterval
	
	ipaddr, err := net.ResolveIPAddr("ip", host)
	if err != nil {
		program.Send(pingUpdate{
			host:   host,
			status: "ERROR",
		})
		return
	}
	pinger.SetIPAddr(ipaddr)
	
	lastRecv := time.Now()
	
	pinger.OnRecv = func(pkt *probing.Packet) {
		lastRecv = time.Now()
		stats := pinger.Statistics()
		program.Send(pingUpdate{
			host:        host,
			status:      "UP",
			packetsSent: stats.PacketsSent,
			packetsRecv: stats.PacketsRecv,
			packetLoss:  stats.PacketLoss,
			minRtt:      stats.MinRtt,
			maxRtt:      stats.MaxRtt,
			avgRtt:      stats.AvgRtt,
			lastRtt:     pkt.Rtt,
		})
	}
	
	pinger.OnSend = func(pkt *probing.Packet) {
		// Send update on each ping sent
		stats := pinger.Statistics()
		// Check if we haven't received in a while
		if time.Since(lastRecv) > downThreshold && stats.PacketsSent > 0 {
			program.Send(pingUpdate{
				host:        host,
				status:      "DOWN",
				packetsSent: stats.PacketsSent,
				packetsRecv: stats.PacketsRecv,
				packetLoss:  stats.PacketLoss,
				minRtt:      stats.MinRtt,
				maxRtt:      stats.MaxRtt,
				avgRtt:      stats.AvgRtt,
			})
		}
	}
	
	// Start pinger
	pinger.Run()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: tuiping <host1> [host2] [host3] ...")
		fmt.Println("Example: tuiping 8.8.8.8 1.1.1.1 google.com")
		os.Exit(1)
	}
	
	hosts := os.Args[1:]
	
	// Sort hosts for consistent display
	sort.Strings(hosts)
	
	m := initialModel(hosts)
	p := tea.NewProgram(m)
	
	// Start background pingers
	for _, host := range hosts {
		go pingUpdater(host, p)
	}
	
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
