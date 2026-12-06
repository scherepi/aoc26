package main

import (
	"bufio"
	"fmt"
	"os"
	"bytes"
	"strconv"
	"slices"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e);
	}
}

func main() {
	fmt.Println("[SYS] advent of code 2026: day 1!");
	fmt.Println("[SYS] reading file:");
	
	wd, _ := os.Getwd();
	path := filepath.Join(wd, "input.txt");
	fmt.Println("reading " + path);
	data, err := os.ReadFile(path);
	check(err);
	scanner := bufio.NewScanner(bytes.NewReader(data));


	type Pair struct { num, freq int; }
	nums := make([]Pair, 0);
	exists := false

	for {
		if (!scanner.Scan()) {
			break;
		}
		exists = false;
		num, err := strconv.Atoi(scanner.Text());
		check(err);
		for i, pair := range nums {
			if pair.num == num {
				nums[i].freq++;
				exists = true;
			}
		}
		if !exists { nums = append(nums, Pair{num, 1}); }
	}
	slices.SortFunc(nums, func(a Pair, b Pair) int {
		if a.freq > b.freq { return 1; }
		if a.freq == b.freq { return 0; }
		if a.freq < b.freq { return -1; }
		return 0;
	})
	key := nums[len(nums) - 1].num * nums[len(nums) - 2].num * nums[len(nums) - 3].num;
	fmt.Printf("top 3 values: [%d, %d, %d]\n\nkey: %d\n", nums[len(nums) - 1].num, nums[len(nums) - 2].num, nums[len(nums) - 3].num, key);
	fmt.Printf("%d %d %d", nums[0].num, nums[1].num, nums[2].num)
}