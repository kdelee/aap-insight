# Installation Guide

## Prerequisites

- Go 1.22 or later
- Git (for building from source)
- Sufficient disk space for log processing
- Network access (if using remote rule configurations)

## Building from Source

### 1. Clone the Repository

```bash
git clone https://github.com/castawayegr/aap-insight
cd aap-insight
```

### 2. Build the Application

```bash
# Build with default settings
go build -o aap-insight

# Or use the Makefile for development builds
make build
```

### 3. Verify Installation

```bash
./aap-insight --help
```

You should see the main help output showing available commands.

## Installation Options

### System-wide Installation

```bash
# Build and install to system PATH
go build -o aap-insight
sudo mv aap-insight /usr/local/bin/
```

### Development Installation

```bash
# Install development tools
make tools

# Run tests
make test

# Build with all quality checks
make all
```

## Binary Releases

Pre-built binaries will be available on the [GitHub Releases](https://github.com/castawayegr/aap-insight/releases) page for common platforms:

- Linux (amd64, arm64, arm)
- macOS (amd64, arm64)
- Windows (amd64)
- FreeBSD (amd64, arm64)

Download the appropriate binary for your platform and make it executable:

```bash
# Linux/macOS
chmod +x aap-insight
sudo mv aap-insight /usr/local/bin/
```

## Configuration

### Default Configuration

The application ships with embedded troubleshooting rules. No additional configuration is required for basic usage.

### Custom Rules

To use custom rule configurations:

1. Create or obtain a custom rules YAML file
2. Host it on a web server or use a local file path
3. Use the `-c`/`--config` flag:

```bash
# Remote URL
./aap-insight analyze-logs -d /path/to/logs -c https://example.com/rules.yaml

# Local file
./aap-insight analyze-logs -d /path/to/logs -c file:///path/to/rules.yaml
```

## Performance Tuning

### Memory Requirements

- **Small datasets** (< 100MB): 512MB RAM minimum
- **Medium datasets** (100MB - 1GB): 2GB RAM recommended  
- **Large datasets** (> 1GB): 4GB+ RAM recommended

### Concurrency Settings

The `-c`/`--concurrency` flag is available for extract-logs and group-logs commands (default: 4 workers):

```bash
# For systems with limited CPU/memory
./aap-insight extract-logs -d /path/to/logs --concurrency 2
./aap-insight group-logs -d /path/to/logs --concurrency 2

# For high-performance systems (match CPU cores)
./aap-insight extract-logs -d /path/to/logs --concurrency 16
./aap-insight group-logs -d /path/to/logs --concurrency 16
```

**Note**: The analyze-logs command does not have a concurrency flag. The `-c` flag for analyze-logs is used for `--config` (custom rules configuration).

### Storage Requirements

- **Input**: Must-gather bundles can be 100MB to 10GB+
- **Output**: Text output files are typically < 10MB
- **Temporary**: No temporary files created during processing

## Troubleshooting Installation

### Go Version Issues

```bash
# Check Go version
go version

# Update Go if needed (Linux example)
sudo rm -rf /usr/local/go
wget https://golang.org/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
```

### Build Failures

```bash
# Clean and rebuild
go clean -cache
go mod download
go mod tidy
go build -o aap-insight
```

### Permission Issues

```bash
# Ensure log directories are readable
sudo chmod -R 755 /path/to/must-gather

# Check file ownership
ls -la /path/to/must-gather
```

### Large File Processing

For very large must-gather bundles:

```bash
# Increase system file descriptor limits
ulimit -n 4096

# Set Go memory limit to prevent OOM
export GOMEMLIMIT=4GiB

# Use lower concurrency to reduce memory usage
./aap-insight extract-logs -d /path/to/logs --concurrency 2
./aap-insight group-logs -d /path/to/logs --concurrency 2

# Process subdirectories separately for analyze-logs
./aap-insight analyze-logs -d /path/to/logs/namespaces/aap
```

## Verification

Test your installation with a sample directory:

```bash
# Create test directory structure
mkdir -p test-logs
echo "2024-01-15T10:30:15Z ERROR: Test error message" > test-logs/test.log

# Test analyze-logs (should find error pattern)
./aap-insight analyze-logs -d test-logs

# Test extract-logs (add Python traceback)
echo "Traceback (most recent call last):" >> test-logs/test.log
echo "  File test.py, line 1" >> test-logs/test.log
echo "ValueError: Test error" >> test-logs/test.log
./aap-insight extract-logs -d test-logs

# Test group-logs (add job ID pattern)
echo "2024-01-15T10:30:15Z automation-job-123 started" >> test-logs/test.log
./aap-insight group-logs -d test-logs

# Test export-rules (view embedded rules)
./aap-insight export-rules | head -20

# Cleanup test directory
rm -rf test-logs
```

## Next Steps

After installation, see:

- [Command Reference](./commands.md) for detailed usage
- [Configuration Guide](./configuration.md) for customization
- [Troubleshooting](./troubleshooting.md) for common issues