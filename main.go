package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"math-skills/stats"
)

func readData(filePath string) ([]int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var data []int
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid number in file: %v", err)
		}
		data = append(data, num)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <datafile>")
		os.Exit(1)
	}
	data, err := readData(os.Args[1])
	if err != nil {
		log.Fatalf("Error reading data: %v", err)
	}
	avg := stats.Average(data)
	med := stats.Median(data)
	varn := stats.Variance(data, avg)
	sd := stats.Stddev(varn)
	fmt.Printf("Average: %d\n", int(math.Round(avg)))
	fmt.Printf("Median: %d\n", int(math.Round(med)))
	fmt.Printf("Variance: %d\n", int(math.Round(varn)))
	fmt.Printf("Standard Deviation: %d\n", int(math.Round(sd)))
}
