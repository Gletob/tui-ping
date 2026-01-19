package main

import (
	"strings"
	"testing"
)

// TestStatusColumnWidth verifies that the Status column width is sufficient
// to display all status values (UP, DOWN, ERROR, UNKNOWN) without truncation.
// The minimum width of 15 accommodates the longest status "UNKNOWN" (7 chars)
// plus additional space for ANSI color codes applied to styled statuses.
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
			styledStatus := styleStatus(tt.status)

			// Verify that the styled status contains the expected text
			// Strip ANSI codes to check the actual content
			plainText := stripANSI(styledStatus)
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

// stripANSI removes ANSI escape codes from a string using a more robust method
func stripANSI(str string) string {
	var result strings.Builder
	result.Grow(len(str)) // Pre-allocate capacity
	i := 0
	for i < len(str) {
		if str[i] == '\x1b' {
			// Handle ESC sequences
			i++
			if i < len(str) {
				if str[i] == '[' {
					// CSI sequence: ESC [ ... letter
					i++
					for i < len(str) {
						ch := str[i]
						if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
							i++
							break
						}
						i++
					}
				} else {
					// Other ESC sequences (skip next char)
					i++
				}
			}
		} else {
			result.WriteByte(str[i])
			i++
		}
	}
	return result.String()
}
