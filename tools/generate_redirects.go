package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"
)

// RedirectTemplate шаблон для генерации Go кода
const RedirectTemplate = `package main

// GeneratedRedirects автоматически сгенерированные редиректы
// Файл создан автоматически, не редактировать вручную
func (rs *RedirectService) LoadGeneratedRedirects() {
{{range .}}
	rs.redirects["{{.From}}"] = Redirect{From: "{{.From}}", To: "{{.To}}", Code: {{.Code}}}
{{end}}
}
`

// Redirect структура редиректа
type Redirect struct {
	From string
	To   string
	Code int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run generate_redirects.go <input_file>")
		fmt.Println("Input file format: from_url to_url status_code")
		fmt.Println("Example: /old-page /new-page 301")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	redirects, err := readRedirectsFromFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	// Генерируем Go код
	tmpl, err := template.New("redirects").Parse(RedirectTemplate)
	if err != nil {
		log.Fatalf("Error parsing template: %v", err)
	}

	outputFile, err := os.Create("generated_redirects.go")
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	defer outputFile.Close()

	err = tmpl.Execute(outputFile, redirects)
	if err != nil {
		log.Fatalf("Error executing template: %v", err)
	}

	fmt.Printf("Generated %d redirects in generated_redirects.go\n", len(redirects))
}

// readRedirectsFromFile читает редиректы из файла
func readRedirectsFromFile(filename string) ([]Redirect, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var redirects []Redirect
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		
		// Пропускаем пустые строки и комментарии
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			fmt.Printf("Warning: Line %d has invalid format: %s\n", lineNum, line)
			continue
		}

		from := parts[0]
		to := parts[1]
		code := 301 // По умолчанию 301

		if len(parts) >= 3 {
			if parts[2] == "301" || parts[2] == "302" || parts[2] == "307" || parts[2] == "308" {
				switch parts[2] {
				case "301":
					code = 301
				case "302":
					code = 302
				case "307":
					code = 307
				case "308":
					code = 308
				}
			} else {
				fmt.Printf("Warning: Line %d has invalid status code: %s\n", lineNum, parts[2])
			}
		}

		redirects = append(redirects, Redirect{
			From: from,
			To:   to,
			Code: code,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return redirects, nil
}
