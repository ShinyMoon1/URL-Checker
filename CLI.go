package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
)

func main() {
	mtx := &sync.RWMutex{}
	wg := &sync.WaitGroup{}

	fmt.Println("═══════════════════════════════════════════════════════════════════")
	fmt.Println("  URL                                      |  Код")
	fmt.Println("═══════════════════════════════════════════════════════════════════")

	wg.Add(112)
	for i := 0; i < 112; i++ {
		go func(lineNum int) {
			defer wg.Done()
			url := ReadFile(mtx, lineNum)
			if !strings.HasPrefix(url, "http") {
				url = "https://" + url
			}

			resp, err := http.Get(url)
			if err != nil {
				fmt.Println(err)
				return
			}
			defer resp.Body.Close()
			fmt.Printf("  %-40s |  %d \n", truncate(url, 40), resp.StatusCode)
		}(i)
	}
	wg.Wait()
}

func ReadFile(mu *sync.RWMutex, currentLine int) string {
	lineNumber := 0
	mu.RLock()
	file, err := os.Open("sites.txt")

	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		if currentLine == lineNumber {
			return fileScanner.Text()
			// fmt.Println(fileScanner.Text())
			// break
		}
		lineNumber++
	}
	mu.RUnlock()
	return ""
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
