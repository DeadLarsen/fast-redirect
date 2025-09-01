package main

import (
	"fmt"
	"os"
)

func main() {
	// Создаем файл с большим количеством редиректов для тестирования
	file, err := os.Create("large_redirects.txt")
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	// Генерируем 1000 редиректов для тестирования
	for i := 1; i <= 1000; i++ {
		from := fmt.Sprintf("/old-page-%d", i)
		to := fmt.Sprintf("/new-page-%d", i)
		code := 301
		
		// Каждый 10-й редирект будет 302
		if i%10 == 0 {
			code = 302
		}
		
		line := fmt.Sprintf("%s %s %d\n", from, to, code)
		file.WriteString(line)
	}

	fmt.Printf("Generated 1000 redirects in large_redirects.txt\n")
	fmt.Println("You can now run: go run tools/generate_redirects.go large_redirects.txt")
}
