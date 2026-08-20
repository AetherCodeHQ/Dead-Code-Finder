# Dead Code Finder

![CI](https://github.com/Qyroxen/Dead-Code-Finder/actions/workflows/ci.yml/badge.svg)
![CodeQL](https://github.com/Qyroxen/Dead-Code-Finder/actions/workflows/codeql.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-yellow.svg)
![Stars](https://img.shields.io/github/stars/Qyroxen/Dead-Code-Finder?style=social)
![Issues](https://img.shields.io/github/issues/Qyroxen/Dead-Code-Finder)
![PRs](https://img.shields.io/github/issues-pr/Qyroxen/Dead-Code-Finder)

> A production-ready CLI tool built with Go

[![Star Badge](https://img.shields.io/github/stars/Qyroxen/Dead-Code-Finder?style=social)](https://github.com/Qyroxen/Dead-Code-Finder/stargazers)

## What is it?

Dead Code Finder is a production-ready CLI tool built with Go. It provides powerful functionality with a beautiful terminal interface.

## Features

- Fast and efficient (written in Go)
- Beautiful CLI with colored output
- Comprehensive documentation
- GitHub Actions CI/CD
- CodeQL security analysis
- Dependabot for dependency updates
- MIT Licensed
- Fully offline - zero cloud dependency

## Quick Start

```bash
# Install
git clone https://github.com/Qyroxen/Dead-Code-Finder.git
cd Dead-Code-Finder
go build -o deadcodefinder .

# Run
./deadcodefinder --help
```

## CLI Usage

```bash
# Basic usage
./deadcodefinder

# With flags
./deadcodefinder --verbose --output json

# Get help
./deadcodefinder --help
```

## Examples

```bash
# Example 1
./deadcodefinder example1

# Example 2
./deadcodefinder example2 --flag value
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o deadcodefinder .

# Lint
golangci-lint run

# Security scan
codeql analyze
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## Security

For security vulnerabilities, please see [SECURITY.md](SECURITY.md).

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <a href="https://github.com/Qyroxen/Dead-Code-Finder/stargazers">
    <img src="https://img.shields.io/github/stars/Qyroxen/Dead-Code-Finder?style=social" alt="Star this repo">
  </a>
  <a href="https://github.com/Qyroxen/Dead-Code-Finder/forks">
    <img src="https://img.shields.io/github/forks/Qyroxen/Dead-Code-Finder?style=social" alt="Fork this repo">
  </a>
  <a href="https://github.com/Qyroxen/Dead-Code-Finder/issues">
    <img src="https://img.shields.io/github/issues/Qyroxen/Dead-Code-Finder" alt="Issues">
  </a>
  <a href="https://github.com/Qyroxen/Dead-Code-Finder/pulls">
    <img src="https://img.shields.io/github/issues-pr/Qyroxen/Dead-Code-Finder" alt="Pull Requests">
  </a>
</p>
