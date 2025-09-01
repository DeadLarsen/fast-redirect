# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2024-09-01

### Added
- High-performance redirect service with in-memory storage
- Support for HTTP status codes 301, 302, 307, 308
- Health check endpoint (`/health`)
- Statistics endpoint (`/stats`)
- JSON structured logging with logrus
- Configuration support via YAML and environment variables
- Docker support with multi-stage builds
- Docker Compose configuration
- Tools for generating redirects from files
- Benchmark tools for performance testing
- Graceful shutdown support
- Makefile for project management
- Comprehensive documentation (README, USAGE, CONTRIBUTING)
- GitHub Actions CI/CD pipeline
- GoReleaser configuration for automated releases
- Support for millions of redirects in memory
- Middleware-based redirect processing
- Command line flags support
- Version information command

### Performance
- Handles 50,000+ requests per second
- Sub-millisecond latency for 95% of requests
- Memory efficient storage (~512MB for 2.5M redirects)

### Documentation
- Russian and English README files
- Detailed usage instructions
- Contributing guidelines
- Code of conduct
- Issue templates
- Pull request templates

### Development
- Go 1.19+ support
- Comprehensive test coverage
- Linting with golangci-lint
- Automated dependency management
- Cross-platform binary builds (Linux, Windows, macOS)
- ARM64 and AMD64 architecture support

[Unreleased]: https://github.com/your-username/fast-redirect/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/your-username/fast-redirect/releases/tag/v1.0.0
