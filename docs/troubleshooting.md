# Troubleshooting Guide

## Common Issues

### Installation Problems

#### Go Version Compatibility

**Problem**: Build fails with "go version not supported"

**Solution**:
```bash
# Check current Go version
go version

# Install Go 1.22 or later
wget https://golang.org/dl/go1.22.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
export PATH=/usr/local/go/bin:$PATH
```

#### Dependency Issues

**Problem**: `go build` fails with module errors

**Solution**:
```bash
# Clean module cache and rebuild
go clean -modcache
go mod download
go mod tidy
go build -o aap-insight
```

### Runtime Issues

#### Permission Denied Errors

**Problem**: "permission denied" when accessing log files

**Solution**:
```bash
# Check directory permissions
ls -la /path/to/must-gather

# Fix permissions if needed
sudo chmod -R 755 /path/to/must-gather

# Run with appropriate user permissions
sudo -u loguser ./aap-insight analyze-logs -d /path/to/must-gather
```

#### Memory Issues

**Problem**: Application crashes with "out of memory" errors

**Solution**:
```bash
# Set memory limits
export GOMEMLIMIT=2GiB
./aap-insight analyze-logs -d /path/to/logs

# Process smaller subdirectories
./aap-insight analyze-logs -d /path/to/logs/namespaces/aap

# For extract-logs and group-logs commands, reduce concurrency
./aap-insight extract-logs -d /path/to/logs -c 2
./aap-insight group-logs -d /path/to/logs -c 2
```

#### File Descriptor Limits

**Problem**: "too many open files" errors

**Solution**:
```bash
# Check current limits
ulimit -n

# Increase file descriptor limit
ulimit -n 4096

# Make permanent (add to /etc/security/limits.conf)
echo "username soft nofile 4096" | sudo tee -a /etc/security/limits.conf
echo "username hard nofile 4096" | sudo tee -a /etc/security/limits.conf
```

### Command-Specific Issues

#### analyze-logs Issues

**Problem**: No rules loaded or no matches found

**Diagnosis**:
```bash
# Check if rules are loading
./aap-insight analyze-logs -d /path/to/logs -v

# Test with simple pattern
echo "ERROR: test error" > test.log
./aap-insight analyze-logs -d . -v
```

**Solutions**:
- Verify rule configuration syntax
- Check directory and file patterns in rules
- Ensure log files contain expected patterns
- Test with embedded rules first

**Problem**: Custom rules not loading

**Diagnosis**:
```bash
# Test rule file accessibility
curl -I https://example.com/rules.yaml

# Validate YAML syntax
python -c "import yaml; print(yaml.safe_load(open('rules.yaml')))"
```

**Solutions**:
```bash
# Use local file for testing
./aap-insight analyze-logs -d /path/to/logs -c file:///path/to/rules.yaml

# Check network connectivity for remote URLs
curl -v https://example.com/rules.yaml

# Verify rule file format
cat rules.yaml | head -20
```

#### extract-logs Issues

**Problem**: No tracebacks found in Python logs

**Diagnosis**:
```bash
# Check file extensions being searched (note: no spaces after commas)
./aap-insight extract-logs -d /path/to/logs -e .log,.txt,.out -v

# Look for actual traceback patterns
grep -r "Traceback" /path/to/logs/
```

**Solutions**:
```bash
# Expand file extension search
./aap-insight extract-logs -d /path/to/logs -e .log,.txt,.out,.err

# Remove date filters if applied
./aap-insight extract-logs -d /path/to/logs

# Check for tracebacks in unexpected locations
find /path/to/logs -name "*.log" -exec grep -l "Traceback" {} \;
```

**Problem**: Traceback extraction is slow

**Solutions**:
```bash
# Increase concurrency
./aap-insight extract-logs -d /path/to/logs -c 8

# Limit to specific file types
./aap-insight extract-logs -d /path/to/logs -e .log

# Use date filtering to reduce scope
./aap-insight extract-logs -d /path/to/logs -s 2024-01-15 -n 2024-01-16
```

#### group-logs Issues

**Problem**: No job groups found

**Diagnosis**:
```bash
# Check for job patterns in logs
grep -r "automation-job" /path/to/logs/
grep -r "job-" /path/to/logs/

# Test with broader pattern
./aap-insight group-logs -d /path/to/logs --include-all-jobs
```

**Solutions**:
```bash
# Try different job patterns
./aap-insight group-logs -d /path/to/logs --include-all-jobs

# Reduce minimum line requirement
./aap-insight group-logs -d /path/to/logs -m 1

# Check file extensions
./aap-insight group-logs -d /path/to/logs -e .log,.txt,.out
```

**Problem**: Timestamp parsing errors

**Diagnosis**:
```bash
# Enable verbose mode to see parsing errors
./aap-insight group-logs -d /path/to/logs -v

# Check timestamp formats in logs
head -5 /path/to/logs/*.log
```

**Solutions**:
- Verify log timestamp formats match expected patterns
- Check for non-standard timestamp formats
- Report timestamp format issues for future support

### Performance Issues

#### Slow Processing

**Diagnosis**:
```bash
# Profile processing time
time ./aap-insight analyze-logs -d /path/to/logs

# Monitor system resources
top -p $(pgrep aap-insight)

# Check disk I/O
iostat -x 1 10
```

**Solutions**:
```bash
# Optimize concurrency for extract-logs and group-logs based on CPU cores
nproc  # Check CPU count
./aap-insight extract-logs -d /path/to/logs -c $(nproc)
./aap-insight group-logs -d /path/to/logs -c $(nproc)

# Process smaller chunks
find /path/to/logs -type d -name "*pod*" | head -10 | xargs -I {} ./aap-insight analyze-logs -d {}

# Use faster storage if available
cp -r /path/to/logs /tmp/logs
./aap-insight analyze-logs -d /tmp/logs
```

#### High Memory Usage

**Diagnosis**:
```bash
# Monitor memory usage
ps aux | grep aap-insight
/usr/bin/time -v ./aap-insight analyze-logs -d /path/to/logs
```

**Solutions**:
```bash
# Set memory limits
export GOMEMLIMIT=2GiB

# Reduce concurrency for extract-logs and group-logs
./aap-insight extract-logs -d /path/to/logs -c 2
./aap-insight group-logs -d /path/to/logs -c 2

# Process subdirectories separately
for dir in /path/to/logs/namespaces/*/; do
    ./aap-insight analyze-logs -d "$dir"
done
```

### Configuration Issues

#### Rule Validation Problems

**Problem**: Invalid rule configuration

**Diagnosis**:
```bash
# Validate YAML syntax
python -c "import yaml; yaml.safe_load(open('rules.yaml'))"

# Check rule structure
./aap-insight analyze-logs -d /path/to/logs -c rules.yaml -v
```

**Solutions**:
```bash
# Start with minimal rule set
cat > minimal-rules.yaml << EOF
rules:
  - name: "Test Rule"
    description: "Test description"
    severity: "low"
    directory: "."
    files: ".*\\.log$"
    pattern: "ERROR"
EOF

# Test minimal rules
./aap-insight analyze-logs -d /path/to/logs -c minimal-rules.yaml
```

#### Network Configuration

**Problem**: Cannot load remote rules

**Diagnosis**:
```bash
# Test network connectivity
curl -v https://example.com/rules.yaml

# Check proxy settings
echo $http_proxy
echo $https_proxy
```

**Solutions**:
```bash
# Configure proxy if needed
export https_proxy=http://proxy.company.com:8080
./aap-insight analyze-logs -d /path/to/logs -c https://example.com/rules.yaml

# Use local copy
curl -o local-rules.yaml https://example.com/rules.yaml
./aap-insight analyze-logs -d /path/to/logs -c file:///$(pwd)/local-rules.yaml
```

## Debugging Techniques

### Verbose Mode

Enable verbose output to understand processing:

```bash
# See rule matching details
./aap-insight analyze-logs -d /path/to/logs -v

# Monitor file processing
./aap-insight group-logs -d /path/to/logs -v
./aap-insight extract-logs -d /path/to/logs -v
```

### Test with Sample Data

Create minimal test cases:

```bash
# Create test directory
mkdir test-logs

# Add test log entries
echo "2024-01-15T10:30:15Z ERROR: Database connection failed" > test-logs/error.log
echo "2024-01-15T10:30:16Z automation-job-123 started" >> test-logs/error.log
echo "Traceback (most recent call last):" >> test-logs/error.log
echo "  File test.py, line 1" >> test-logs/error.log
echo "ValueError: Test error" >> test-logs/error.log

# Test each command
./aap-insight analyze-logs -d test-logs
./aap-insight extract-logs -d test-logs  
./aap-insight group-logs -d test-logs
```

### Incremental Testing

Test with progressively larger datasets:

```bash
# Start with single file
echo "ERROR: test" > single.log
./aap-insight analyze-logs -d .

# Test with small directory
cp -r /path/to/logs/sample small-test
./aap-insight analyze-logs -d small-test

# Scale up gradually
./aap-insight analyze-logs -d /path/to/logs/namespaces/aap
./aap-insight analyze-logs -d /path/to/logs
```

## Getting Help

### Log Collection

When reporting issues, collect:

```bash
# System information
uname -a
go version
./aap-insight --help

# Error reproduction
./aap-insight analyze-logs -d /path/to/logs -v > debug.log 2>&1

# Sample data (anonymized)
head -10 /path/to/logs/*.log > sample-logs.txt
```

### Performance Profiling

For performance issues:

```bash
# Time execution
time ./aap-insight analyze-logs -d /path/to/logs

# Memory profiling
/usr/bin/time -v ./aap-insight analyze-logs -d /path/to/logs

# System monitoring during execution
top -p $(pgrep aap-insight) > performance.log &
./aap-insight analyze-logs -d /path/to/logs
```

### Environment Details

Include environment information:

```bash
# System resources
free -h
df -h
ulimit -a

# Go environment
go env

# Network configuration (if using remote rules)
curl -I https://example.com/rules.yaml
```

## Known Limitations

### File Size Limits

- **Single Log Line**: Maximum 10MB per individual log line (scanner buffer limit)
- **Single File**: No hard limit on file size, but very large files (>1GB) may impact performance
- **Total Dataset**: Limited by available memory and processing time
- **Concurrent Files**: Limited by file descriptor limits (default 4 concurrent workers)

### Pattern Matching

- **Regex Performance**: Complex patterns may slow processing
- **Memory Usage**: Large numbers of matches consume memory
- **Unicode Support**: Full UTF-8 support, some edge cases possible

### Timestamp Parsing

- **Supported Formats**:
  - ISO 8601: `2024-01-15T10:30:45.123456Z`, `2024-01-15T10:30:45+00:00`
  - RFC 3339: `2024-01-15T10:30:45Z`
  - Space-separated: `2024-01-15 10:30:45`
  - Syslog format: `Oct 15 14:30:45`
  - Date only: `2024-01-15`
- **Timezone Handling**: UTC (Z suffix) and offset timezones (+/-HH:MM) supported
- **Precision**: Supports nanosecond, microsecond, millisecond, and second precision
- **Custom Formats**: Limited to predefined patterns listed above

## Best Practices

### Performance Optimization

1. **Start Small**: Test with sample data first
2. **Tune Concurrency**: For extract-logs and group-logs, match CPU cores for CPU-bound tasks (use `-c` flag)
3. **Filter Early**: Use date filters, severity filters, and file extensions to reduce scope
4. **Monitor Resources**: Watch memory and disk usage during processing
5. **Process Subdirectories**: Break large must-gather archives into smaller chunks

### Rule Development

1. **Test Incrementally**: Start with simple patterns
2. **Use Specific Patterns**: Avoid overly broad regex patterns
3. **Validate Rules**: Test rules with known good and bad data
4. **Document Patterns**: Comment complex regex patterns

### Production Usage

1. **Resource Planning**: Allocate sufficient memory and CPU
2. **Access Control**: Ensure proper permissions on log directories
3. **Error Handling**: Plan for partial failures and retries
4. **Output Management**: Consider log rotation and cleanup