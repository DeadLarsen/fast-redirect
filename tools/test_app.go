package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Тестируем health endpoint
	fmt.Println("Testing health endpoint...")
	resp, err := client.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Health status: %d\n", resp.StatusCode)
	resp.Body.Close()

	// Тестируем редирект
	fmt.Println("\nTesting redirect...")
	resp, err = client.Get("http://localhost:8080/old-page")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Redirect status: %d\n", resp.StatusCode)
	fmt.Printf("Location header: %s\n", resp.Header.Get("Location"))
	resp.Body.Close()

	// Тестируем статистику
	fmt.Println("\nTesting stats...")
	resp, err = client.Get("http://localhost:8080/stats")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Stats status: %d\n", resp.StatusCode)
	resp.Body.Close()

	fmt.Println("\nAll tests completed successfully!")
}
