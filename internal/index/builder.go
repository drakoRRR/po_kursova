package index

import (
	"bufio"
	"os"
	"strings"
)

func (idx *InvertedIndex) BuildIndex(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	docName := filePath

	for scanner.Scan() {
		line := scanner.Text()
		words := strings.Fields(line)
		for _, w := range words {
			cleaned := strings.ToLower(strings.Trim(w, ".,!?;:\"'()[]{}"))
			if cleaned != "" {
				idx.Add(cleaned, docName)
			}
		}
	}
	return scanner.Err()
}
