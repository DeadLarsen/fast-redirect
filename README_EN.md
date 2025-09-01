# Fast Redirect Service

[![CI](https://github.com/your-username/fast-redirect/workflows/CI/badge.svg)](https://github.com/your-username/fast-redirect/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-username/fast-redirect)](https://goreportcard.com/report/github.com/your-username/fast-redirect)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Release](https://img.shields.io/github/release/your-username/fast-redirect.svg)](https://github.com/your-username/fast-redirect/releases/latest)

High-performance redirect service built with Go for handling millions of URLs.

> **Русский**: [README.md](README.md)

## Features

- 🚀 **High Performance** - handles thousands of requests per second
- 💾 **In-Memory Storage** - all redirects stored in RAM for maximum speed
- 🔧 **Flexible Configuration** - supports various HTTP status codes (301, 302, 307, 308)
- 📊 **Built-in Monitoring** - statistics and health check endpoints
- 🐳 **Docker Support** - ready-to-use container images
- 🔄 **Graceful Shutdown** - proper service termination

## Architecture

```
[Client] → [Nginx] → [Fast Redirect Service] → [Your Application]
                    or
[Client] → [Fast Redirect Service] → [Nginx] → [Your Application]
```

## Installation

### Requirements

- Go 1.19+
- Docker (optional)

## Quick Start

1. **Clone the repository:**
```bash
git clone https://github.com/your-username/fast-redirect.git
cd fast-redirect
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Run the service:**
```bash
go run main.go
```

4. **Test it:**
```bash
go run tools/test_app.go
```

You should see:
```
Testing health endpoint...
Health status: 200

Testing redirect...
Redirect status: 301
Location header: /new-page

Testing stats...
Stats status: 200

All tests completed successfully!
```

### Using Docker

```bash
# Build and run with Docker Compose
docker-compose up -d

# Or build manually
docker build -t fast-redirect .
docker run -p 8080:8080 fast-redirect
```

### Download Binary

Download pre-built binaries from [Releases](https://github.com/your-username/fast-redirect/releases/latest).

## Configuration

### Redirect File Format

Create a `redirects.txt` file:

```
/old-page /new-page 301
/legacy /modern 301
/redirect-test https://example.com 302
```

Where:
- First column: source URL
- Second column: target URL  
- Third column (optional): HTTP status code (default: 301)

### Generate Go Code

For millions of redirects, use the generator:

```bash
go run tools/generate_redirects.go redirects.txt
```

This creates an optimized `generated_redirects.go` file.

## API Endpoints

### Redirect
```
GET /any-path
```
Automatically redirects if path is found.

### Health Check
```
GET /health
```
Returns service status.

### Statistics
```
GET /stats
```
Returns service statistics:
```json
{
  "total_redirects": 2500000,
  "memory_usage_mb": 512,
  "uptime": "2h30m15s",
  "timestamp": 1703123456
}
```

## Performance

### Expected Results

- **2.5M redirects in memory**: ~512MB RAM
- **Throughput**: 50,000+ requests/second
- **Latency**: <1ms for 95% of requests

### Benchmarking

```bash
go run tools/benchmark.go
```

## Nginx Integration

### Option 1: Fast Redirect Service before Nginx

```nginx
upstream fast_redirect {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name example.com;
    
    location / {
        proxy_pass http://fast_redirect;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### Option 2: Fast Redirect Service after Nginx

```nginx
server {
    listen 80;
    server_name example.com;
    
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

## Monitoring

### Health Check
```bash
curl http://localhost:8080/health
```

### Statistics
```bash
curl http://localhost:8080/stats
```

### Logging

Logs are output in JSON format for easy parsing:
```json
{
  "level": "info",
  "msg": "Redirect executed",
  "from": "/old-page",
  "to": "/new-page",
  "code": 301,
  "ip": "192.168.1.1",
  "time": "2024-01-01T12:00:00Z"
}
```

## Development

### Project Management

Use Makefile for convenient management:

```bash
# Show help
make help

# Build
make build

# Run
make run

# Docker
make docker-build
make docker-run

# Testing
make benchmark

# Clean
make clean
```

### Environment Setup

```bash
# Clone repository
git clone https://github.com/your-username/fast-redirect.git
cd fast-redirect

# Install dependencies
go mod download

# Run tests
go test ./...

# Start application
go run main.go

# Test functionality
go run tools/test_app.go
```

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Quick Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Create a Pull Request

## Support

- 📖 [Documentation](USAGE.md)
- 🐛 [Report Bug](https://github.com/your-username/fast-redirect/issues/new?template=bug_report.md)
- 💡 [Request Feature](https://github.com/your-username/fast-redirect/issues/new?template=feature_request.md)
- 💬 [Discussions](https://github.com/your-username/fast-redirect/discussions)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Authors

- **Author** - Project creator
- See also the list of [contributors](https://github.com/your-username/fast-redirect/contributors) who participated in this project.

## Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin) - for HTTP server
- [Logrus](https://github.com/sirupsen/logrus) - for logging
- [Viper](https://github.com/spf13/viper) - for configuration

---

⭐ If this project was helpful, please give it a star!
