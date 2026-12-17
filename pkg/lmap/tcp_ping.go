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
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// TCPPingResult holds the result of a TCP ping scan for a single host
type TCPPingResult struct {
	Host      net.IP
	Alive     bool
	OpenPorts []int
}

// ParsePorts parses a port specification string into a list of port numbers.
// Supports single ports ("80"), ranges ("80-90"), and comma-separated ("80,443,8080").
func ParsePorts(spec string) ([]int, error) {
	var ports []int
	seen := make(map[int]bool)

	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			low, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
			if err != nil {
				return nil, fmt.Errorf("invalid port range: %s", part)
			}
			high, err := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err != nil {
				return nil, fmt.Errorf("invalid port range: %s", part)
			}
			if low < 1 || high > 65535 || low > high {
				return nil, fmt.Errorf("invalid port range: %s (must be 1-65535)", part)
			}
			for p := low; p <= high; p++ {
				if !seen[p] {
					ports = append(ports, p)
					seen[p] = true
				}
			}
		} else {
			p, err := strconv.Atoi(part)
			if err != nil || p < 1 || p > 65535 {
				return nil, fmt.Errorf("invalid port: %s", part)
			}
			if !seen[p] {
				ports = append(ports, p)
				seen[p] = true
			}
		}
	}

	if len(ports) == 0 {
		return nil, fmt.Errorf("no valid ports specified")
	}
	return ports, nil
}

// TCPPing attempts a TCP connection to the given IP and port.
// Returns true if the connection succeeds (port is open).
func TCPPing(ip net.IP, port int, timeout time.Duration) bool {
	addr := net.JoinHostPort(ip.String(), strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// TCPScan scans the given IP for open ports and returns the result.
// A host is considered alive if at least one port is open.
func TCPScan(ip net.IP, ports []int, timeout time.Duration) TCPPingResult {
	result := TCPPingResult{
		Host:  ip,
		Alive: false,
	}

	for _, port := range ports {
		if TCPPing(ip, port, timeout) {
			result.Alive = true
			result.OpenPorts = append(result.OpenPorts, port)
		}
	}

	return result
}

// CommonPorts returns a list of commonly scanned ports
var CommonPorts = []int{
	21, 22, 23, 25, 53, 80, 110, 111, 135, 139,
	143, 443, 445, 993, 995, 1723, 3306, 3389, 5900, 8080,
}
