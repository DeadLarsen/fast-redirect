package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// BenchmarkResult результат теста производительности
type BenchmarkResult struct {
	TotalRequests    int
	SuccessfulRequests int
	FailedRequests   int
	TotalTime        time.Duration
	RequestsPerSecond float64
	AverageResponseTime time.Duration
	MinResponseTime   time.Duration
	MaxResponseTime   time.Duration
}

// BenchmarkConfig конфигурация теста
type BenchmarkConfig struct {
	URL           string
	Concurrency   int
	TotalRequests int
	Timeout       time.Duration
}

// generateRandomPath генерирует случайный путь для тестирования
func generateRandomPath() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 10)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return "/" + string(b)
}

// runBenchmark выполняет тест производительности
func runBenchmark(config BenchmarkConfig) BenchmarkResult {
	client := &http.Client{
		Timeout: config.Timeout,
	}

	var wg sync.WaitGroup
	results := make(chan time.Duration, config.TotalRequests)
	errors := make(chan error, config.TotalRequests)

	startTime := time.Now()

	// Запускаем горутины для конкурентных запросов
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			for {
				select {
				case <-time.After(config.Timeout):
					return
				default:
					// Генерируем случайный путь для тестирования
					path := generateRandomPath()
					testURL := config.URL + path
					
					reqStart := time.Now()
					resp, err := client.Get(testURL)
					reqDuration := time.Since(reqStart)
					
					if err != nil {
						errors <- err
						continue
					}
					
					resp.Body.Close()
					results <- reqDuration
				}
			}
		}()
	}

	// Собираем результаты
	var responseTimes []time.Duration
	successCount := 0
	failCount := 0

	// Ждем завершения всех горутин
	wg.Wait()
	close(results)
	close(errors)

	// Обрабатываем ошибки
	for err := range errors {
		if err != nil {
			failCount++
		}
	}

	// Обрабатываем результаты
	for duration := range results {
		responseTimes = append(responseTimes, duration)
		successCount++
	}

	totalTime := time.Since(startTime)

	// Вычисляем статистику
	var min, max time.Duration
	var total time.Duration
	
	if len(responseTimes) > 0 {
		min = responseTimes[0]
		max = responseTimes[0]
		for _, duration := range responseTimes {
			if duration < min {
				min = duration
			}
			if duration > max {
				max = duration
			}
			total += duration
		}
	}

	avgResponseTime := time.Duration(0)
	if len(responseTimes) > 0 {
		avgResponseTime = total / time.Duration(len(responseTimes))
	}

	requestsPerSecond := float64(successCount) / totalTime.Seconds()

	return BenchmarkResult{
		TotalRequests:      config.TotalRequests,
		SuccessfulRequests: successCount,
		FailedRequests:     failCount,
		TotalTime:          totalTime,
		RequestsPerSecond:  requestsPerSecond,
		AverageResponseTime: avgResponseTime,
		MinResponseTime:    min,
		MaxResponseTime:    max,
	}
}

// printResults выводит результаты теста
func printResults(result BenchmarkResult) {
	fmt.Println("=== Результаты теста производительности ===")
	fmt.Printf("Всего запросов: %d\n", result.TotalRequests)
	fmt.Printf("Успешных запросов: %d\n", result.SuccessfulRequests)
	fmt.Printf("Неудачных запросов: %d\n", result.FailedRequests)
	fmt.Printf("Общее время: %v\n", result.TotalTime)
	fmt.Printf("Запросов в секунду: %.2f\n", result.RequestsPerSecond)
	fmt.Printf("Среднее время ответа: %v\n", result.AverageResponseTime)
	fmt.Printf("Минимальное время ответа: %v\n", result.MinResponseTime)
	fmt.Printf("Максимальное время ответа: %v\n", result.MaxResponseTime)
	
	if result.SuccessfulRequests > 0 {
		successRate := float64(result.SuccessfulRequests) / float64(result.TotalRequests) * 100
		fmt.Printf("Процент успешных запросов: %.2f%%\n", successRate)
	}
}

func main() {
	// Конфигурация теста
	config := BenchmarkConfig{
		URL:           "http://localhost:8080",
		Concurrency:   100,        // Количество одновременных горутин
		TotalRequests: 10000,      // Общее количество запросов
		Timeout:       30 * time.Second,
	}

	fmt.Println("Запуск теста производительности...")
	fmt.Printf("URL: %s\n", config.URL)
	fmt.Printf("Конкурентность: %d\n", config.Concurrency)
	fmt.Printf("Всего запросов: %d\n", config.TotalRequests)
	fmt.Printf("Таймаут: %v\n", config.Timeout)
	fmt.Println()

	// Запускаем тест
	result := runBenchmark(config)

	// Выводим результаты
	printResults(result)

	// Дополнительные рекомендации
	fmt.Println("\n=== Рекомендации ===")
	if result.RequestsPerSecond < 1000 {
		fmt.Println("⚠️  Производительность ниже ожидаемой. Проверьте:")
		fmt.Println("   - Настройки сервера")
		fmt.Println("   - Количество редиректов в памяти")
		fmt.Println("   - Системные ресурсы")
	} else if result.RequestsPerSecond > 10000 {
		fmt.Println("✅ Отличная производительность!")
	} else {
		fmt.Println("✅ Хорошая производительность")
	}

	if result.AverageResponseTime > 10*time.Millisecond {
		fmt.Println("⚠️  Время ответа выше ожидаемого")
	} else {
		fmt.Println("✅ Время ответа в норме")
	}
}
