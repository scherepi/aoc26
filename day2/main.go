package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e);
	}
}

type Robot struct {
	position string;
}

const landbase string = "roygbv"

func (r *Robot) Navigate(target rune) int {
	fmt.Println("[ROBOT] navigating to " + string(target));

	landscape := r.position + landbase
	fmt.Println("[ROBOT] surveying landscape: " + landscape);
	index := strings.IndexRune(landscape, target);
	fmt.Printf("[ROBOT] found target at index %d\n", index);
	if index == 0 { return 6; }
	if index == -1 { return 0; }
	trimPoint := strings.Index(landscape, "v") + 1;
	if trimPoint < index { trimPoint = strings.LastIndex(landscape, "v") + 1; }
	r.position = landscape[index:trimPoint];
	fmt.Printf("[ROBOT] set new position %s\n", r.position);
	return index;
}

func main() {
	fmt.Println("[SYS] advent of code 2026 - day 2!");
	fmt.Println("[SYS] beginning solution")

	wd, err := os.Getwd();
	check(err);
	path := filepath.Join(wd, "input.txt");
	fmt.Println("[DBG] reading path " + path);
	data, err := os.ReadFile(path)
	check(err);
	scanner := bufio.NewScanner(bytes.NewReader(data));
	scanner.Split(bufio.ScanRunes);

	r := &Robot{position: landbase}; 
	sum := 0;
	for {
		if (!scanner.Scan()) {
			check(scanner.Err());
			break;
		}
		sum += r.Navigate([]rune(scanner.Text())[0]) // gotta convert it to a rune in a really funky way
		fmt.Printf("[DBG] current sum: %d\n", sum);
		fmt.Printf("[DBG] position: %s\n", r.position);
	}
	fmt.Printf("[SYS] sum is %d\n", sum);
}