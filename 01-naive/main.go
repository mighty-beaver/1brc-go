package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Record struct {
	Max   float64
	Min   float64
	Sum   float64
	Count int
	City  string
}

func (r *Record) String() string {
	mean := math.Round(r.Sum/float64(r.Count)*10.0) / 10.0
	return fmt.Sprintf("%s=%.1f/%.1f/%.1f", r.City, r.Min, mean, r.Max)
}

func main() {
	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("took %.3f seconds\n", elapsed.Seconds())
	}()

	data := make(map[string]*Record, 10_000)

	f, _ := os.Open("../measurements.txt")
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			panic(err)
		}
	}(f)

	reader := bufio.NewReader(f)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSuffix(line, "\n")

		parts := strings.Split(line, ";")

		city := parts[0]
		temp, _ := strconv.ParseFloat(parts[1], 64)

		if _, ok := data[city]; !ok {
			data[city] = &Record{
				Max:   temp,
				Min:   temp,
				Sum:   temp,
				City:  city,
				Count: 1,
			}
			continue
		}

		record := data[city]
		record.Max = math.Max(record.Max, temp)
		record.Min = math.Min(record.Min, temp)
		record.Sum = record.Sum + temp
		record.Count = record.Count + 1

	}

	keys := make([]string, 0, len(data))
	for city := range data {
		keys = append(keys, city)
	}
	sort.Strings(keys)

	fmt.Print("{")
	for index, city := range keys {
		fmt.Print(data[city])
		if index != len(keys)-1 {
			fmt.Print(", ")
		}
	}
	fmt.Print("}")

	fmt.Println()

}
