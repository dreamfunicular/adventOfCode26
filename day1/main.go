package main

import (
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {
	// WDIL? If you're being lazy and want to read, use os.RF. Think "old and sleepy? rest fast"
	b, err := os.ReadFile("./input1")

	if err != nil {
		fmt.Println(err)
		return
	}

	str := string(b[:])
	
	sArr := strings.Split(str, "\n")
	
	var freqs [1000]int
	for i := 0; i < len(sArr); i++ {
		// WDIL? strconv is the Atoi library
		idx, err := strconv.Atoi(sArr[i])

		if err == nil {
			freqs[idx] ++
		}
	}

	// WDIL?  When assigning n left values, you need n right values
	n1, _ := strconv.Atoi(sArr[0])
	n2, _ := strconv.Atoi(sArr[0])
	n3, _ := strconv.Atoi(sArr[0])

	// WDIL? When dealing with logical bugs, look for single character errors
	for i := 0; i < 1000; i++ {
		if freqs[i] < freqs[n3] && freqs[i] > 0 {
			if freqs[i] < freqs[n2] && freqs[i] > 0{
				if freqs[i] < freqs[n1] && freqs[i] > 0 {
					n3 = n2
					n2 = n1
					n1 = i
					continue
				}
				
				n3 = n2
				n2 = i
				continue
			}

			n3 = i
		}
	}

	fmt.Println(n1 * n2 * n3)
}
