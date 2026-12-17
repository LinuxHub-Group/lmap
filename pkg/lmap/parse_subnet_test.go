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
	"testing"
)

func TestGetAllIPsFromCIDR_RemovesBroadcastAndNetwork(t *testing.T) {
	// /24 = 256 addresses, should remove .0 and .255
	hosts, err := GetAllIPsFromCIDR("192.168.1.0/24", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hosts) != 254 {
		t.Errorf("/24: got %d hosts, want 254 (network and broadcast removed)", len(hosts))
	}
	if hosts[0].host.String() != "192.168.1.1" {
		t.Errorf("first IP = %s, want 192.168.1.1", hosts[0].host.String())
	}
	if hosts[len(hosts)-1].host.String() != "192.168.1.254" {
		t.Errorf("last IP = %s, want 192.168.1.254", hosts[len(hosts)-1].host.String())
	}
}

func TestGetAllIPsFromCIDR_Slash30(t *testing.T) {
	// /30 = 4 addresses, should remove network and broadcast → 2 hosts
	hosts, err := GetAllIPsFromCIDR("10.0.0.0/30", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hosts) != 2 {
		t.Errorf("/30: got %d hosts, want 2 (network and broadcast removed)", len(hosts))
	}
	if hosts[0].host.String() != "10.0.0.1" {
		t.Errorf("first IP = %s, want 10.0.0.1", hosts[0].host.String())
	}
	if hosts[1].host.String() != "10.0.0.2" {
		t.Errorf("last IP = %s, want 10.0.0.2", hosts[1].host.String())
	}
}

func TestGetAllIPsFromCIDR_Slash31(t *testing.T) {
	// /31 = 2 addresses (RFC 3021 point-to-point), keep all
	hosts, err := GetAllIPsFromCIDR("10.0.0.0/31", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hosts) != 2 {
		t.Errorf("/31: got %d hosts, want 2 (all kept for point-to-point)", len(hosts))
	}
}

func TestGetAllIPsFromCIDR_Slash32(t *testing.T) {
	// /32 = 1 address, keep it
	hosts, err := GetAllIPsFromCIDR("10.0.0.1/32", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hosts) != 1 {
		t.Errorf("/32: got %d hosts, want 1", len(hosts))
	}
}

func TestGetAllIPsFromCIDR_ExcludeSingleIP(t *testing.T) {
	hosts, err := GetAllIPsFromCIDR("10.0.0.0/30", []string{"10.0.0.1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// /30 after broadcast removal = 2 hosts (10.0.0.1, 10.0.0.2), then exclude 10.0.0.1 → 1 host
	if len(hosts) != 1 {
		t.Errorf("got %d hosts, want 1", len(hosts))
	}
	if hosts[0].host.String() != "10.0.0.2" {
		t.Errorf("remaining IP = %s, want 10.0.0.2", hosts[0].host.String())
	}
}

func TestGetAllIPsFromCIDR_ExcludeSubnet(t *testing.T) {
	hosts, err := GetAllIPsFromCIDR("10.0.0.0/24", []string{"10.0.0.128/25"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// /24 = 254 hosts (after broadcast removal), exclude upper half (128-254 = 127 hosts) → 127 hosts
	if len(hosts) != 127 {
		t.Errorf("got %d hosts, want 127", len(hosts))
	}
}

func TestIsExcluded(t *testing.T) {
	tests := []struct {
		ip       string
		excludes []string
		expected bool
	}{
		{"10.0.0.1", []string{"10.0.0.1"}, true},
		{"10.0.0.2", []string{"10.0.0.1"}, false},
		{"10.0.0.5", []string{"10.0.0.0/24"}, true},
		{"10.0.1.5", []string{"10.0.0.0/24"}, false},
		{"10.0.0.5", []string{"10.0.0.1", "10.0.0.0/24"}, true},
	}

	for _, tt := range tests {
		result := isExcluded(tt.ip, tt.excludes)
		if result != tt.expected {
			t.Errorf("isExcluded(%s, %v) = %v, want %v", tt.ip, tt.excludes, result, tt.expected)
		}
	}
}
