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
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestParseOutputFormat(t *testing.T) {
	tests := []struct {
		input    string
		expected OutputFormat
		hasError bool
	}{
		{"text", FormatText, false},
		{"", FormatText, false},
		{"csv", FormatCSV, false},
		{"json", FormatJSON, false},
		{"yaml", FormatYAML, false},
		{"yml", FormatYAML, false},
		{"JSON", FormatJSON, false},
		{"Csv", FormatCSV, false},
		{"xml", "", true},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		f, err := ParseOutputFormat(tt.input)
		if tt.hasError && err == nil {
			t.Errorf("ParseOutputFormat(%q) expected error, got nil", tt.input)
		}
		if !tt.hasError && err != nil {
			t.Errorf("ParseOutputFormat(%q) unexpected error: %v", tt.input, err)
		}
		if f != tt.expected {
			t.Errorf("ParseOutputFormat(%q) = %q, want %q", tt.input, f, tt.expected)
		}
	}
}

func TestFormatJSON(t *testing.T) {
	hosts := []HostInfo{
		{host: net.ParseIP("192.168.1.1"), isUsed: true},
		{host: net.ParseIP("192.168.1.2"), isUsed: false},
		{host: net.ParseIP("192.168.1.3"), isUsed: true},
	}

	var buf bytes.Buffer
	err := FormatOutput(&buf, hosts, 100*time.Millisecond, FormatJSON)
	if err != nil {
		t.Fatalf("FormatOutput JSON error: %v", err)
	}

	var result ScanResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("JSON parse error: %v", err)
	}

	if result.Total != 3 {
		t.Errorf("Total = %d, want 3", result.Total)
	}
	if result.UsedCount != 2 {
		t.Errorf("UsedCount = %d, want 2", result.UsedCount)
	}
	if result.FreeCount != 1 {
		t.Errorf("FreeCount = %d, want 1", result.FreeCount)
	}
	if len(result.UsedIPs) != 2 {
		t.Errorf("UsedIPs length = %d, want 2", len(result.UsedIPs))
	}
}

func TestFormatCSV(t *testing.T) {
	hosts := []HostInfo{
		{host: net.ParseIP("10.0.0.1"), isUsed: true},
		{host: net.ParseIP("10.0.0.2"), isUsed: false},
	}

	var buf bytes.Buffer
	err := FormatOutput(&buf, hosts, 50*time.Millisecond, FormatCSV)
	if err != nil {
		t.Fatalf("FormatOutput CSV error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Errorf("CSV lines = %d, want 3 (header + 2 rows)", len(lines))
	}
	if lines[0] != "ip,status" {
		t.Errorf("CSV header = %q, want %q", lines[0], "ip,status")
	}
	if !strings.Contains(lines[1], "10.0.0.1") || !strings.Contains(lines[1], "used") {
		t.Errorf("CSV row 1 = %q, expected 10.0.0.1,used", lines[1])
	}
}

func TestFormatYAML(t *testing.T) {
	hosts := []HostInfo{
		{host: net.ParseIP("172.16.0.1"), isUsed: true},
	}

	var buf bytes.Buffer
	err := FormatOutput(&buf, hosts, 200*time.Millisecond, FormatYAML)
	if err != nil {
		t.Fatalf("FormatOutput YAML error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "used_count: 1") {
		t.Errorf("YAML missing used_count, got:\n%s", output)
	}
	if !strings.Contains(output, "- \"172.16.0.1\"") {
		t.Errorf("YAML missing IP entry, got:\n%s", output)
	}
}

func TestFormatText(t *testing.T) {
	hosts := []HostInfo{
		{host: net.ParseIP("192.168.1.1"), isUsed: true},
		{host: net.ParseIP("192.168.1.2"), isUsed: false},
	}

	var buf bytes.Buffer
	err := FormatOutput(&buf, hosts, 100*time.Millisecond, FormatText)
	if err != nil {
		t.Fatalf("FormatOutput text error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "已使用IP") {
		t.Errorf("Text output missing '已使用IP', got:\n%s", output)
	}
	if !strings.Contains(output, "未使用IP") {
		t.Errorf("Text output missing '未使用IP', got:\n%s", output)
	}
}

func TestFormatEmptyHosts(t *testing.T) {
	var buf bytes.Buffer
	err := FormatOutput(&buf, nil, 10*time.Millisecond, FormatJSON)
	if err != nil {
		t.Fatalf("FormatOutput with empty hosts error: %v", err)
	}

	var result ScanResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("JSON parse error: %v", err)
	}
	if result.Total != 0 {
		t.Errorf("Total = %d, want 0", result.Total)
	}
}
