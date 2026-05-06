package ascii

import (
	"bufio"
	"fmt"
	"os"
)

const asciiStart = 32
const asciiEnd = 126

func LoadBanner(filename string) (map[rune][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("could not open banner file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	bannerMap := make(map[rune][]string)

	currentChar := rune(asciiStart)
	var block []string

	for scanner.Scan() {
		line := scanner.Text()

		//Skip leading empty line
		if line == "" && len(block) == 0 {
			continue
		}

		block = append(block, line)

		//Each character is represented by 8 lines
		if len(block) == 8 {
			if currentChar > asciiEnd {
				break
			}

			//Store a copy of the block
			bannerMap[currentChar] = append([]string{}, block...)

			block = nil
			currentChar++
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading banner fil: %v", err)
	}

	//Validate full ASCII range loaded
	if currentChar <= asciiEnd {
		return nil, fmt.Errorf("incomplete banner file")
	}

	return bannerMap, nil
}
