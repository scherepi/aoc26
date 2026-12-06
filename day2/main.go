package day2

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"bufio"
	"bytes"
)

func check(e error) {
	if e != nil {
		panic(e);
	}
}

type Robot struct {
	position string;
}

const landscape = "roygbv"

func (r *Robot) Navigate(next string) int {
	fmt.Println("[ROBOT] navigating to " + next);
	return 0;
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

	r := &Robot{position: "r"}; 

	for {
		if (!scanner.Scan()) {
			check(scanner.Err());
			break;
		}

		r.Navigate(scanner.Text())
	}
}