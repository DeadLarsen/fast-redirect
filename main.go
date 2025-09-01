package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// Redirect структура для хранения редиректа
type Redirect struct {
	From string `json:"from"`
	To   string `json:"to"`
	Code int    `json:"code"`
}

// RedirectService сервис для управления редиректами
type RedirectService struct {
	redirects map[string]Redirect
	logger    *logrus.Logger
}

// NewRedirectService создает новый сервис редиректов
func NewRedirectService(logger *logrus.Logger) *RedirectService {
	return &RedirectService{
		redirects: make(map[string]Redirect),
		logger:    logger,
	}
}

// LoadRedirects загружает редиректы в память
func (rs *RedirectService) LoadRedirects() {
	// Загружаем сгенерированные редиректы если файл существует
	if _, err := os.Stat("generated_redirects.go"); err == nil {
		rs.LoadGeneratedRedirects()
	} else {
		// Для примера создаем несколько тестовых редиректов
		rs.redirects["/old-page"] = Redirect{From: "/old-page", To: "/new-page", Code: 301}
		rs.redirects["/legacy"] = Redirect{From: "/legacy", To: "/modern", Code: 301}
		rs.redirects["/redirect-test"] = Redirect{From: "/redirect-test", To: "https://example.com", Code: 302}
	}
	
	rs.logger.Infof("Loaded %d redirects", len(rs.redirects))
}

// GetRedirect возвращает редирект по пути
func (rs *RedirectService) GetRedirect(path string) (Redirect, bool) {
	redirect, exists := rs.redirects[path]
	return redirect, exists
}

// Stats возвращает статистику сервиса
func (rs *RedirectService) Stats() map[string]interface{} {
	return map[string]interface{}{
		"total_redirects": len(rs.redirects),
		"memory_usage_mb": 0, // Можно добавить реальное использование памяти
	}
}

// Server HTTP сервер
type Server struct {
	router           *gin.Engine
	redirectService  *RedirectService
	logger           *logrus.Logger
	port             string
	readTimeout      time.Duration
	writeTimeout     time.Duration
	maxHeaderBytes   int
}

// NewServer создает новый HTTP сервер
func NewServer(redirectService *RedirectService, logger *logrus.Logger, port string) *Server {
	// Отключаем логи Gin в продакшене для производительности
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()
	router.Use(gin.Recovery())
	
	server := &Server{
		router:          router,
		redirectService: redirectService,
		logger:          logger,
		port:            port,
		readTimeout:     5 * time.Second,
		writeTimeout:    10 * time.Second,
		maxHeaderBytes:  1 << 20, // 1MB
	}
	
	server.setupRoutes()
	return server
}

// setupRoutes настраивает маршруты
func (s *Server) setupRoutes() {
	// Статистика и health check
	s.router.GET("/health", s.healthCheck)
	s.router.GET("/stats", s.getStats)
	
	// Middleware для обработки редиректов
	s.router.Use(s.redirectMiddleware())
}

// redirectMiddleware middleware для обработки редиректов
func (s *Server) redirectMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Пропускаем уже обработанные маршруты
		if c.IsAborted() {
			return
		}
		
		// Проверяем, является ли это маршрутом для редиректов
		path := c.Request.URL.Path
		if path == "/health" || path == "/stats" {
			return
		}
		
		// Обрабатываем редирект
		s.handleRedirect(c)
	}
}

// handleRedirect обрабатывает все запросы и выполняет редирект если нужно
func (s *Server) handleRedirect(c *gin.Context) {
	path := c.Request.URL.Path
	
	// Отладочная информация
	s.logger.WithFields(logrus.Fields{
		"method": c.Request.Method,
		"path":   path,
		"original_path": c.Request.URL.Path,
		"param_path": c.Param("path"),
		"ip":     c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
	}).Info("Request received")
	
	// Проверяем есть ли редирект
	redirect, exists := s.redirectService.GetRedirect(path)
	if !exists {
		// Если редиректа нет, возвращаем 404
		s.logger.WithField("path", path).Warn("Redirect not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	
	// Выполняем редирект
	statusCode := redirect.Code
	if statusCode == 0 {
		statusCode = http.StatusMovedPermanently // 301 по умолчанию
	}
	
	// Логируем редирект
	s.logger.WithFields(logrus.Fields{
		"from":   redirect.From,
		"to":     redirect.To,
		"code":   statusCode,
		"ip":     c.ClientIP(),
	}).Info("Redirect executed")
	
	// Выполняем редирект
	c.Redirect(statusCode, redirect.To)
}

// healthCheck проверка здоровья сервиса
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   "fast-redirect",
	})
}

// getStats возвращает статистику сервиса
func (s *Server) getStats(c *gin.Context) {
	stats := s.redirectService.Stats()
	stats["uptime"] = time.Since(startTime).String()
	stats["timestamp"] = time.Now().Unix()
	
	c.JSON(http.StatusOK, stats)
}

// Run запускает сервер
func (s *Server) Run() error {
	srv := &http.Server{
		Addr:           ":" + s.port,
		Handler:        s.router,
		ReadTimeout:    s.readTimeout,
		WriteTimeout:   s.writeTimeout,
		MaxHeaderBytes: s.maxHeaderBytes,
	}
	
	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Fatalf("Failed to start server: %v", err)
		}
	}()
	
	s.logger.Infof("Server started on port %s", s.port)
	
	// Ожидаем сигнал для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	s.logger.Info("Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		s.logger.Fatal("Server forced to shutdown:", err)
	}
	
	s.logger.Info("Server exited")
	return nil
}

var (
	startTime time.Time
	version   = "dev"
	commit    = "none"
	date      = "unknown"
)

func main() {
	startTime = time.Now()
	
	// Парсим флаги командной строки
	port := flag.String("port", "8080", "Port to listen on")
	configFile := flag.String("config", "", "Configuration file path")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()
	
	// Показываем версию если запрошено
	if *showVersion {
		fmt.Printf("Fast Redirect Service\n")
		fmt.Printf("Version: %s\n", version)
		fmt.Printf("Commit: %s\n", commit)
		fmt.Printf("Build Date: %s\n", date)
		return
	}
	
	// Инициализируем логгер
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)
	
	// Загружаем конфигурацию
	if *configFile != "" {
		viper.SetConfigFile(*configFile)
		if err := viper.ReadInConfig(); err != nil {
			logger.Fatalf("Failed to read config file: %v", err)
		}
	}
	
	// Устанавливаем порт из конфигурации если есть
	if viper.IsSet("server.port") {
		*port = viper.GetString("server.port")
	}
	
	// Создаем сервис редиректов
	redirectService := NewRedirectService(logger)
	redirectService.LoadRedirects()
	
	// Создаем и запускаем сервер
	server := NewServer(redirectService, logger, *port)
	
	logger.Info("Starting Fast Redirect Service...")
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
