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
	"os"
	"sync"
	"time"
)

const (
	OUTPUT_IP_PER_LINE   = 3
	MAX_CONCURRENT_PINGS = 100
)

// CheckIP scans the given subnets for active hosts
// subnets: list of CIDR notation networks to scan
// excludes: list of IPs or subnets to exclude from scanning
// isVerbose: if true, print detailed information during scanning
<<<<<<< HEAD
// retries: number of ping attempts per host (handles ICMP packet loss)
func CheckIP(subnets, excludes []string, isVerbose bool, retries int) {
=======
// format: output format (text, csv, json, yaml)
// outputFile: optional file path to write results to (empty = stdout only)
func CheckIP(subnets, excludes []string, isVerbose bool, format OutputFormat, outputFile string) {
>>>>>>> feature/issue-9-output-format
	checkerGroup := &sync.WaitGroup{}
	t := time.Now()

	semaphore := make(chan struct{}, MAX_CONCURRENT_PINGS)

	var allHosts []HostInfo
	for _, subnet := range subnets {
		hosts, err := GetAllIPsFromCIDR(subnet, excludes)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error parsing subnet %s: %v\n", subnet, err)
			continue
		}
		allHosts = append(allHosts, hosts...)
	}

	for index := range allHosts {
		checkerGroup.Add(1)
		semaphore <- struct{}{}

		go func(index int) {
			defer checkerGroup.Done()
			defer func() { <-semaphore }()

			allHosts[index].isUsed = Ping(allHosts[index].host, retries)
			if isVerbose {
				if allHosts[index].isUsed {
					fmt.Println("已使用IP：", allHosts[index].host.String())
				} else {
					fmt.Println("未使用IP：", allHosts[index].host.String())
				}
			}
		}(index)
	}

	checkerGroup.Wait()
	elapsed := time.Since(t)
	_, _ = fmt.Fprintln(os.Stderr, "IP扫描完成,耗时", elapsed)

<<<<<<< HEAD
	if outputFile != "" {
		if err := WriteOutputFile(outputFile, allHosts, elapsed, format); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "结果已写入: %s\n", outputFile)
		}
	}

	if err := FormatOutput(os.Stdout, allHosts, elapsed, format); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
=======
// CheckTCP scans the given subnets for active hosts using TCP connections
// ports: list of TCP ports to probe
// timeout: connection timeout per port
func CheckTCP(subnets, excludes []string, isVerbose bool, ports []int, timeout time.Duration) {
	checkerGroup := &sync.WaitGroup{}
	t := time.Now()
	semaphore := make(chan struct{}, MAX_CONCURRENT_PINGS)

	var allHosts []HostInfo
	for _, subnet := range subnets {
		hosts, err := GetAllIPsFromCIDR(subnet, excludes)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error parsing subnet %s: %v\n", subnet, err)
			continue
		}
		allHosts = append(allHosts, hosts...)
	}

	type tcpResult struct {
		index     int
		openPorts []int
	}
	resultCh := make(chan tcpResult, len(allHosts))

	for index := range allHosts {
		checkerGroup.Add(1)
		semaphore <- struct{}{}

		go func(index int) {
			defer checkerGroup.Done()
			defer func() { <-semaphore }()

			result := TCPScan(allHosts[index].host, ports, timeout)
			if result.Alive {
				allHosts[index].isUsed = true
			}
			resultCh <- tcpResult{index: index, openPorts: result.OpenPorts}

			if isVerbose {
				status := "未使用IP"
				if result.Alive {
					status = "已使用IP"
				}
				fmt.Printf("%s：%s", status, allHosts[index].host.String())
				if result.Alive && len(result.OpenPorts) > 0 {
					fmt.Printf(" (开放端口: %v)", result.OpenPorts)
				}
				fmt.Println()
			}
		}(index)
	}

	checkerGroup.Wait()
	close(resultCh)

	elapsed := time.Since(t)
	_, _ = fmt.Fprintln(os.Stderr, "TCP扫描完成,耗时", elapsed)
	fmt.Println("已使用IP：")
	printIPList(allHosts, true)
	fmt.Println("未使用IP：")
	printIPList(allHosts, false)
}

// printIPList prints the list of IPs based on the filter
func printIPList(hosts []HostInfo, boolFilter bool) {
	position := 1

	for _, hostInfo := range hosts {
		if boolFilter == hostInfo.isUsed {
			fmt.Print(hostInfo.host.String())
			if position%OUTPUT_IP_PER_LINE == 0 {
				fmt.Println()
			} else {
				fmt.Print(", ")
			}
			position++
		}
	}

	if position > 1 && (position-1)%OUTPUT_IP_PER_LINE != 0 {
		fmt.Println()
	} else if position == 1 {
		fmt.Println("(无)")
>>>>>>> feature/issue-12-tcping
	}
}
