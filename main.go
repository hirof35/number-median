package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func median(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, errors.New("数値が入力されていません")
	}

	for _, v := range nums {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("不正な数値（NaNまたは無限大）が含まれています: %v", v)
		}
	}

	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid], nil
	}
	return (sorted[mid-1] + sorted[mid]) / 2.0, nil
}

func parseTokens(tokens []string) ([]float64, error) {
	var nums []float64
	for _, tok := range tokens {
		for _, part := range strings.Split(tok, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			v, err := strconv.ParseFloat(part, 64)
			if err != nil {
				return nil, fmt.Errorf("無効な数値です: %q", part)
			}
			nums = append(nums, v)
		}
	}
	return nums, nil
}

func readStdinTokens() []string {
	var tokens []string
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		tokens = append(tokens, scanner.Text())
	}
	return tokens
}

func main() {
	var rawTokens []string
	if len(os.Args) > 1 {
		rawTokens = os.Args[1:]
	} else {
		rawTokens = readStdinTokens()
	}

	nums, err := parseTokens(rawTokens)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	med, err := median(nums)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(med)
}
