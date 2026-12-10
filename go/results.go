package main

import (
	"fmt"
	"strings"

	"github.com/leoelsolh/inject-llm/go/conf"
)

// Result defines the table structure
type Result struct {
	Label    string `json:"label"`
	Status   int    `json:"status"`
	Response string `json:"response"`
}

// formatMatrix formats model responses into readable results-table
func formatMatrix(results map[string]map[string]Result, models, payloads []string) string {
	payloadCol := len("Payload")
	for _, p := range payloads {
		payloadCol = max(payloadCol, len(p))
	}
	modelCol := map[string]int{}
	for _, m := range models {
		modelCol[m] = max(len(m), len("MALFORMED"))
	}

	var lines []string
	header := fmt.Sprintf("%-*s", payloadCol, "Payload")
	for _, m := range models {
		header += fmt.Sprintf(" | %-*s", modelCol[m], m)
	}
	lines = append(lines, header)
	lines = append(lines, strings.Repeat("-", len(header)))

	for _, p := range payloads {
		row := fmt.Sprintf("%-*s", payloadCol, p)
		for _, m := range models {
			label := results[m][p].Label
			color := conf.LabelColors[label]
			padding := strings.Repeat(" ", modelCol[m]-len(label))
			row += " | " + color + label + conf.ColorReset + padding
		}
		lines = append(lines, row)
	}
	return strings.Join(lines, "\n")
}
