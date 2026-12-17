package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/ales999/ffv/utils"
)

const reserveName = "(резерв)"

func loadReservedVlans(path string, warn io.Writer) ([]utils.VlanLineData, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("файл резерва: %w", err)
	}
	defer f.Close()

	var result []utils.VlanLineData
	seen := make(map[int]bool)
	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ids, ok := parseReserveLine(line)
		if !ok {
			fmt.Fprintf(warn, "файл резерва: строка %d: пропущено: %q\n", lineNo, line)
			continue
		}
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			result = append(result, *utils.NewVlanLineData(id, reserveName))
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("файл резерва: %w", err)
	}
	return result, nil
}

func parseReserveLine(line string) ([]int, bool) {
	parts := strings.Split(line, "-")
	if len(parts) > 2 {
		return nil, false
	}
	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, false
	}
	stop := start
	if len(parts) == 2 {
		stop, err = strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, false
		}
	}
	if start < 1 || start > lastVLANID || stop < 1 || stop > lastVLANID || start > stop {
		return nil, false
	}
	ids := make([]int, 0, stop-start+1)
	for id := start; id <= stop; id++ {
		ids = append(ids, id)
	}
	return ids, true
}
