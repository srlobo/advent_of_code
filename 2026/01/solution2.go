package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const (
	MaxUint = ^uint(0)
	MaxInt  = int(MaxUint >> 1)
)

func main() {
	filePath := os.Args[1]
	readFile, err := os.Open(filePath)
	if err != nil {
		fmt.Println(err)
	} else {
		defer readFile.Close()
	}

	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)

	numbers := make(map[int]int)

	for fileScanner.Scan() {
		buff := fileScanner.Text()
		fmt.Println(buff)
		n, _ := strconv.Atoi(buff)
		numbers[n]++
	}

	var res []int

	for {
		current := MaxInt
		currentFreq := MaxInt
		for n, i := range numbers {
			fmt.Printf("%d -> %d\n", n, i)
			if currentFreq > i {
				current = n
				currentFreq = i
			}
		}
		res = append(res, current)
		delete(numbers, current)

		if len(res) == 3 {
			break
		}
	}
	fmt.Println(res[0] * res[1] * res[2])
}
