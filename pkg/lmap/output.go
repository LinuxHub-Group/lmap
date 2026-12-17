/*
 *     lmap (LinuxHub's Nmap) is the nmap next generation pro plus max.
 *     Copyright (C) <2021>  <LinuxHub-Group>
 *
 *     This program is free software: you can redistribute it and/or modify
 *     it under the terms of the GNU General Public License as published by
 *     the Free Software Foundation, either version 3 of the License, or
 *     (at your option) any later version.
 *
 *     This program is distributed in the hope that it will be useful,
 *     but WITHOUT ANY WARRANTY; without even the implied warranty of
 *     MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 *     GNU General Public License for more details.
 *
 *     You should have received a copy of the GNU General Public License
 *     along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package lmap

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// OutputFormat represents the supported output formats
type OutputFormat string

const (
	FormatText OutputFormat = "text"
	FormatCSV  OutputFormat = "csv"
	FormatJSON OutputFormat = "json"
	FormatYAML OutputFormat = "yaml"
)

// ScanResult holds the complete scan results for structured output
type ScanResult struct {
	UsedIPs   []string `json:"used_ips" yaml:"used_ips"`
	UnusedIPs []string `json:"unused_ips" yaml:"unused_ips"`
	Elapsed   string   `json:"elapsed" yaml:"elapsed"`
	Total     int      `json:"total" yaml:"total"`
	UsedCount int      `json:"used_count" yaml:"used_count"`
	FreeCount int      `json:"free_count" yaml:"free_count"`
}

// ParseOutputFormat parses a string into an OutputFormat
func ParseOutputFormat(s string) (OutputFormat, error) {
	switch strings.ToLower(s) {
	case "text", "":
		return FormatText, nil
	case "csv":
		return FormatCSV, nil
	case "json":
		return FormatJSON, nil
	case "yaml", "yml":
		return FormatYAML, nil
	default:
		return "", fmt.Errorf("unsupported output format: %s (supported: text, csv, json, yaml)", s)
	}
}

// FormatOutput writes the scan results in the specified format
func FormatOutput(w io.Writer, hosts []HostInfo, elapsed time.Duration, format OutputFormat) error {
	result := buildResult(hosts, elapsed)

	switch format {
	case FormatJSON:
		return formatJSON(w, result)
	case FormatCSV:
		return formatCSV(w, result)
	case FormatYAML:
		return formatYAML(w, result)
	default:
		return formatText(w, result)
	}
}

func buildResult(hosts []HostInfo, elapsed time.Duration) ScanResult {
	result := ScanResult{
		Elapsed: elapsed.Round(time.Millisecond).String(),
		Total:   len(hosts),
	}
	for _, h := range hosts {
		ipStr := h.host.String()
		if h.isUsed {
			result.UsedIPs = append(result.UsedIPs, ipStr)
			result.UsedCount++
		} else {
			result.UnusedIPs = append(result.UnusedIPs, ipStr)
			result.FreeCount++
		}
	}
	if result.UsedIPs == nil {
		result.UsedIPs = []string{}
	}
	if result.UnusedIPs == nil {
		result.UnusedIPs = []string{}
	}
	return result
}

func formatJSON(w io.Writer, result ScanResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func formatCSV(w io.Writer, result ScanResult) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	if err := cw.Write([]string{"ip", "status"}); err != nil {
		return err
	}
	for _, ip := range result.UsedIPs {
		if err := cw.Write([]string{ip, "used"}); err != nil {
			return err
		}
	}
	for _, ip := range result.UnusedIPs {
		if err := cw.Write([]string{ip, "unused"}); err != nil {
			return err
		}
	}
	return nil
}

func formatYAML(w io.Writer, result ScanResult) error {
	fmt.Fprintf(w, "elapsed: %q\n", result.Elapsed)
	fmt.Fprintf(w, "total: %d\n", result.Total)
	fmt.Fprintf(w, "used_count: %d\n", result.UsedCount)
	fmt.Fprintf(w, "free_count: %d\n", result.FreeCount)
	fmt.Fprintln(w, "used_ips:")
	for _, ip := range result.UsedIPs {
		fmt.Fprintf(w, "  - %q\n", ip)
	}
	fmt.Fprintln(w, "unused_ips:")
	for _, ip := range result.UnusedIPs {
		fmt.Fprintf(w, "  - %q\n", ip)
	}
	return nil
}

func formatText(w io.Writer, result ScanResult) error {
	fmt.Fprintf(w, "已使用IP (%d):\n", result.UsedCount)
	printIPListText(w, result.UsedIPs)
	fmt.Fprintf(w, "\n未使用IP (%d):\n", result.FreeCount)
	printIPListText(w, result.UnusedIPs)
	fmt.Fprintln(w)
	return nil
}

func printIPListText(w io.Writer, ips []string) {
	if len(ips) == 0 {
		fmt.Fprintln(w, "(无)")
		return
	}
	for i, ip := range ips {
		fmt.Fprint(w, ip)
		if (i+1)%OUTPUT_IP_PER_LINE == 0 || i == len(ips)-1 {
			fmt.Fprintln(w)
		} else {
			fmt.Fprint(w, ", ")
		}
	}
}

// WriteOutputFile writes the scan result to a file in the specified format
func WriteOutputFile(path string, hosts []HostInfo, elapsed time.Duration, format OutputFormat) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()
	return FormatOutput(f, hosts, elapsed, format)
}
