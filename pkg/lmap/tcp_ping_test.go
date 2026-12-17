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
	"net"
	"testing"
	"time"
)

func TestParsePorts(t *testing.T) {
	tests := []struct {
		input    string
		expected []int
		hasError bool
	}{
		{"80", []int{80}, false},
		{"80,443", []int{80, 443}, false},
		{"80-82", []int{80, 81, 82}, false},
		{"22,80,8000-8002", []int{22, 80, 8000, 8001, 8002}, false},
		{"80,80", []int{80}, false},
		{"", nil, true},
		{"0", nil, true},
		{"65536", nil, true},
		{"abc", nil, true},
		{"100-50", nil, true},
	}

	for _, tt := range tests {
		ports, err := ParsePorts(tt.input)
		if tt.hasError && err == nil {
			t.Errorf("ParsePorts(%q) expected error", tt.input)
		}
		if !tt.hasError && err != nil {
			t.Errorf("ParsePorts(%q) unexpected error: %v", tt.input, err)
		}
		if !tt.hasError && len(ports) != len(tt.expected) {
			t.Errorf("ParsePorts(%q) = %v, want %v", tt.input, ports, tt.expected)
		}
	}
}

func TestTCPPingUnreachable(t *testing.T) {
	ip := net.ParseIP("192.0.2.1")
	result := TCPPing(ip, 80, 500*time.Millisecond)
	if result {
		t.Error("TCPPing to unreachable IP should return false")
	}
}

func TestTCPScanUnreachable(t *testing.T) {
	ip := net.ParseIP("192.0.2.1")
	result := TCPScan(ip, []int{80, 443}, 500*time.Millisecond)
	if result.Alive {
		t.Error("TCPScan to unreachable IP should not be alive")
	}
	if len(result.OpenPorts) != 0 {
		t.Errorf("Expected no open ports, got %v", result.OpenPorts)
	}
}

func TestCommonPortsNotEmpty(t *testing.T) {
	if len(CommonPorts) == 0 {
		t.Error("CommonPorts should not be empty")
	}
}
