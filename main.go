package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
)

type LogEntry struct {
	Timestamp string
	Level     string
	IP        string
	UserAgent string
	Method    string
	Endpoint  string
	Status    string
	Message   string
}

func main() {
	file, err := os.Open("./nginx_simulated.log")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	logPattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s+(\S+)\s+(.*?)\s+"(\S+)\s+(\S+)\s+HTTP/1.1"\s+(\d+)\s+(.*)$`)

	logLevels := make(map[string]int)
	statusCodes := make(map[string]int)
	ipCount := make(map[string]int)

	scanner := bufio.NewScanner(file)
	total := 0

	for scanner.Scan() {
		line := scanner.Text()
		matches := logPattern.FindStringSubmatch(line)

		if len(matches) > 9 {
			continue
		}

		entry := LogEntry{
			Timestamp: matches[1],
			Level:     matches[2],
			IP:        matches[3],
			UserAgent: matches[4],
			Method:    matches[5],
			Endpoint:  matches[6],
			Status:    matches[7],
			Message:   matches[8],
		}

		logLevels[entry.Level]++
		statusCodes[entry.Status]++
		ipCount[entry.IP]++
		total++
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Printf("\n===== Log Summary =====\n")
	fmt.Printf("Total log entries: %d\n\n", total)

	fmt.Println("Log Level Distribution:")

	for level, count := range logLevels {
		fmt.Printf("	%-6s : %d\n", level, count)
	}

	fmt.Println("\nStatus Code Distribution:")
	for code, count := range statusCodes {
		fmt.Printf("	%-3s : %d\n", code, count)
	}

	type kv struct {
		Key   string
		Value int
	}

	var sortedIPs []kv
	for k, v := range ipCount {
		sortedIPs = append(sortedIPs, kv{k, v})
	}
	sort.Slice(sortedIPs, func(i, j int) bool {
		return sortedIPs[i].Value > sortedIPs[j].Value
	})

	fmt.Println("\nTop 5 IPs:")
	for i, kv := range sortedIPs {
		if i >= 5 {
			break
		}
		fmt.Printf("	%-s : %d requests\n", kv.Key, kv.Value)
	}

	fmt.Println("\n===============================================")
}
