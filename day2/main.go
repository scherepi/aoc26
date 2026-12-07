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

const landbase = "roygbv"

func (r *Robot) Navigate(target rune) int {
	fmt.Println("[ROBOT] navigating to " + string(target));

	landscape := r.position + landbase
	if target == rune(landscape[0]) { return 6; }

	index := strings.IndexRune(landscape, target);
	if index == -1 {
		return 0;
	}
	r.position = landscape[index:strings.Index(landscape, "v")];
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

	r := &Robot{position: "roygbv"}; 
	sum := 0;
	for {
		if (!scanner.Scan()) {
			check(scanner.Err());
			break;
		}

		sum += r.Navigate([]rune(scanner.Text())[0]) // gotta convert it to a rune in a really funky way
		fmt.Printf("[DBG] current sum: %d\n", sum);
	}
	fmt.Printf("[SYS] sum is %d\n", sum);
}