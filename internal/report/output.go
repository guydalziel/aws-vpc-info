// Package report renders a vpc.Report as human-readable, optionally
// colourized text. It never calls AWS itself.
package report

import (
	"fmt"
	"regexp"
	"strings"
)

// Colorizer wraps text in ANSI colour codes when enabled. The zero value is
// disabled (colours off); use NewColorizer to construct one explicitly.
type Colorizer struct {
	enabled bool
}

// NewColorizer returns a Colorizer that applies ANSI colours iff enabled.
func NewColorizer(enabled bool) Colorizer {
	return Colorizer{enabled: enabled}
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func section(title string, colors Colorizer) {
	fmt.Println()
	label := strings.ToUpper(title)
	fmt.Println(colors.bold(label))
	fmt.Println(colors.cyan(strings.Repeat("-", visibleLen(label))))
	fmt.Println()
}

func empty() {
	fmt.Println()
}

func pageHeader(title string, colors Colorizer) {
	width := visibleLen(title) + 4
	line := strings.Repeat("-", width)
	fmt.Println(colors.cyan(line))
	fmt.Println(colors.bold("| " + title + " |"))
	fmt.Println(colors.cyan(line))
	fmt.Println()
}

func subsection(title string, colors Colorizer) {
	fmt.Println()
	fmt.Println(colors.bold("  " + title))
	fmt.Println()
}

func resourceHeader(title string, colors Colorizer) {
	fmt.Println(colors.bold("  " + title))
	fmt.Println(colors.cyan("  " + strings.Repeat("-", visibleLen(title))))
	fmt.Println()
}

func resourceGap() {
	fmt.Println()
}

func printResourceRows(rows [][]string) {
	for _, row := range rows {
		value := "-"
		if len(row) > 1 && row[1] != "" {
			value = row[1]
		}
		fmt.Printf("  %s: %s\n", row[0], value)
	}
}

func printRows(rows [][]string) {
	for _, row := range rows {
		if row[1] == "" {
			row[1] = "-"
		}
		fmt.Printf("  %-24s %s\n", row[0]+":", row[1])
	}
}

func printTable(headers []string, rows [][]string) {
	printTableWithIndent("  ", headers, rows)
}

func printIndentedTable(headers []string, rows [][]string) {
	printTableWithIndent("    ", headers, rows)
}

func printTableWithIndent(indent string, headers []string, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	widths := make([]int, len(headers))
	for i, header := range headers {
		widths[i] = visibleLen(header)
	}
	for _, row := range rows {
		for i := range headers {
			cell := "-"
			if i < len(row) && row[i] != "" {
				cell = row[i]
			}
			if width := visibleLen(cell); width > widths[i] {
				widths[i] = width
			}
		}
	}

	printTableRow(indent, headers, widths, true)
	for _, row := range rows {
		cells := make([]string, len(headers))
		for i := range headers {
			cells[i] = "-"
			if i < len(row) && row[i] != "" {
				cells[i] = row[i]
			}
		}
		printTableRow(indent, cells, widths, false)
	}
}

func printTableRow(indent string, cells []string, widths []int, header bool) {
	fmt.Print(indent)
	for i, cell := range cells {
		if i > 0 {
			fmt.Print("  ")
		}
		fmt.Print(cell)
		if i < len(cells)-1 {
			fmt.Print(strings.Repeat(" ", widths[i]-visibleLen(cell)))
		}
	}
	fmt.Println()
	if header {
		fmt.Print(indent)
		for i, width := range widths {
			if i > 0 {
				fmt.Print("  ")
			}
			fmt.Print(strings.Repeat("-", width))
		}
		fmt.Println()
	}
}

func visibleLen(value string) int {
	return len(ansiPattern.ReplaceAllString(value, ""))
}

func (c Colorizer) bold(text string) string {
	if !c.enabled {
		return text
	}
	return "\033[1m" + text + "\033[0m"
}

func (c Colorizer) bool(value string) string {
	if strings.EqualFold(value, "true") {
		return c.green(value)
	}
	if strings.EqualFold(value, "false") {
		return c.yellow(value)
	}
	return value
}

func (c Colorizer) status(value string) string {
	lower := strings.ToLower(value)
	switch lower {
	case "available", "active", "associated", "attached", "in-use", "running", "enabled", "passed", "allow", "accepted", "available-zone":
		return c.green(value)
	case "pending", "pending-acceptance", "initiating-request", "provisioning", "attaching", "detaching", "deleting", "stopping", "shutting-down":
		return c.yellow(value)
	case "failed", "failing", "deleted", "deleted-connection", "rejected", "expired", "blackhole", "deny", "stopped", "terminated":
		return c.red(value)
	default:
		return c.cyan(value)
	}
}

func (c Colorizer) green(text string) string { return c.wrap("32", text) }

func (c Colorizer) yellow(text string) string { return c.wrap("33", text) }

func (c Colorizer) red(text string) string { return c.wrap("31", text) }

func (c Colorizer) cyan(text string) string { return c.wrap("36", text) }

func (c Colorizer) wrap(code string, text string) string {
	if !c.enabled || text == "" {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}
