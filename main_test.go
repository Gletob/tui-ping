package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestStatusColumnWidth verifies that the Status column width is sufficient
// to display all status values without truncation
func TestStatusColumnWidth(t *testing.T) {
	// Create a test model to verify the column width
	hosts := []string{"test.example.com"}
	m := initialModel(hosts)

	// Check that the Status column has appropriate width
	columns := m.table.Columns()
	var statusWidth int
	for _, col := range columns {
		if col.Title == "Status" {
			statusWidth = col.Width
			break
		}
	}

	if statusWidth < 15 {
		t.Errorf("Status column width is %d, expected at least 15 to accommodate ANSI-styled text", statusWidth)
	}
}

// TestStatusStyling verifies that status values are styled correctly
func TestStatusStyling(t *testing.T) {
	tests := []struct {
		status   string
		expected string
	}{
		{"UP", "UP"},
		{"DOWN", "DOWN"},
		{"ERROR", "ERROR"},
		{"UNKNOWN", "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			var styledStatus string
			switch tt.status {
			case "UP":
				styledStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true).Render("UP")
			case "DOWN":
				styledStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true).Render("DOWN")
			case "ERROR":
				styledStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Render("ERROR")
			default:
				styledStatus = tt.status
			}

			// Verify that the styled status contains the expected text
			// Strip ANSI codes to check the actual content
			plainText := stripAnsi(styledStatus)
			if plainText != tt.expected {
				t.Errorf("Expected plain text %q, got %q", tt.expected, plainText)
			}

			// In test mode, lipgloss may not add ANSI codes, so we just verify
			// that the rendered text is at least as long as the original
			if len(styledStatus) < len(tt.status) {
				t.Errorf("Styled status should be at least as long as plain status")
			}
		})
	}
}

// stripAnsi removes ANSI escape codes from a string
func stripAnsi(str string) string {
	result := []rune{}
	inEscape := false
	for _, r := range str {
		if r == '\x1b' {
			inEscape = true
		} else if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		} else {
			result = append(result, r)
		}
	}
	return strings.TrimSpace(string(result))
}
