# Configuration Guide

## Overview

`aap-insight` uses a flexible configuration system that supports:

- **Embedded Rules**: Built-in troubleshooting rules (default)
- **External Rules**: Custom rules loaded from URLs or files
- **Environment Variables**: Runtime configuration options
- **Command-line Flags**: Per-execution overrides

## Rule Configuration

### Default Embedded Rules

The application ships with embedded troubleshooting rules located in `internal/rules/baseline_troubleshooting_rules.yaml`. These rules cover common Ansible Automation Platform issues.

### Custom Rule Configuration

#### Rule File Format

Rules are defined in YAML format:

```yaml
rules:
  - name: "Database Connection Error"
    description: "Detects database connection failures"
    severity: "critical"
    directory: "."
    files: ".*\\.log$"
    pattern: "(?i)(database.*connection.*failed|connection.*refused.*database)"
    
  - name: "Pod Restart Loop"
    description: "Identifies pods restarting frequently"
    severity: "high" 
    directory: "namespaces/.*/pods"
    files: ".*\\.log$"
    pattern: "(?i)(restart.*loop|restarting.*container)"
```

#### Rule Properties

| Property | Description | Required | Example |
|----------|-------------|----------|---------|
| `name` | Unique rule identifier | Yes | `"Database Connection Error"` |
| `description` | Human-readable explanation | Yes | `"Detects database connection failures"` |
| `severity` | Issue severity level | Yes | `"critical"`, `"high"`, `"medium"`, `"low"` |
| `directory` | Directory pattern (regex) | Yes | `"."`, `"namespaces/.*/pods"` |
| `files` | File name pattern (regex) | Yes | `".*\\.log$"`, `"controller.*\\.log$"` |
| `pattern` | Log content pattern (regex) | Yes | `"(?i)error.*database"` |

#### Severity Levels

Rules are prioritized by severity:

1. **Critical** 🔥 - System-breaking issues
2. **High** 🔴 - Service-impacting problems  
3. **Medium** 🟠 - Performance or functionality issues
4. **Low** 🟡 - Warnings or minor concerns

### Loading Custom Rules

#### From URL

```bash
./aap-insight analyze-logs -d /path/to/logs -c https://example.com/custom-rules.yaml
```

#### From Local File

```bash
./aap-insight analyze-logs -d /path/to/logs -c file:///path/to/custom-rules.yaml
```


## Command-Specific Options

### analyze-logs Options

The `analyze-logs` command supports additional filtering and configuration options:

#### Severity Filtering

Filter analysis results by severity levels using the `-s, --severities` flag:

```bash
# Show only critical and high severity issues
./aap-insight analyze-logs -d /path/to/logs -s critical,high

# Show only critical severity rules
./aap-insight analyze-logs -d /path/to/logs -s critical

# Show medium and low severity rules
./aap-insight analyze-logs -d /path/to/logs -s medium,low
```

**Supported severity levels:** `critical`, `high`, `medium`, `low` (case-insensitive)

### group-logs Options

The `group-logs` command includes several filtering options for job analysis:

#### Job ID Filtering

Filter for specific automation job IDs using the `-j, --job-id` flag:

```bash
# Filter for automation-job-12345
./aap-insight group-logs -d /path/to/logs -j 12345

# Filter for job-12345 (with -a flag for all jobs pattern)
./aap-insight group-logs -d /path/to/logs -j 12345 -a

# Combine with other filters
./aap-insight group-logs -d /path/to/logs -j 12345 -i "error,warning"
```

#### String Filtering

Use include and exclude filters for targeted log analysis:

```bash
# Include only lines containing "error" or "warning" (case-insensitive)
./aap-insight group-logs -d /path/to/logs -i "error,warning"

# Combine include and exclude filters
./aap-insight group-logs -d /path/to/logs -i "automation-job" -f "debug,trace"
```

### extract-logs Options

The `extract-logs` command supports frequency-based filtering:

#### Minimum Matches Filtering

Show only tracebacks that occur frequently using the `-m, --min-matches` flag:

```bash
# Show only tracebacks that occur 5 or more times
./aap-insight extract-logs -d /path/to/logs -m 5
```

## Environment Variables

### Go Runtime Variables

The application respects standard Go runtime environment variables for performance tuning:

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `GOMAXPROCS` | Go runtime CPU limit | Auto | `8` |
| `GOMEMLIMIT` | Go runtime memory limit | Auto | `4GiB` |

### Example Configuration

```bash
# Runtime tuning for resource-constrained environments
export GOMAXPROCS=4
export GOMEMLIMIT=2GiB

# Run analysis with tuned settings
./aap-insight analyze-logs -d /path/to/logs
```

**Note**: Concurrency and verbose settings should be configured using command-line flags (`-c` for concurrency, `-v` for verbose) rather than environment variables.

## Advanced Configuration

### Custom Rule Examples

#### Application-Specific Rules

```yaml
rules:
  - name: "Controller API Timeout"
    description: "Automation Controller API timeouts"
    severity: "high"
    directory: "namespaces/.*/pods"
    files: "automation-controller.*\\.log$"
    pattern: "(?i)timeout.*waiting.*api"
    
  - name: "Hub Sync Error"
    description: "Automation Hub sync failures"
    severity: "medium"
    directory: "namespaces/.*/pods"
    files: "automation-hub.*\\.log$"
    pattern: "(?i)sync.*failed|collection.*download.*error"
```

#### Infrastructure Rules

```yaml
rules:
  - name: "Storage Full"
    description: "Disk space exhaustion"
    severity: "critical"
    directory: "."
    files: ".*\\.log$"
    pattern: "(?i)(no space left|disk.*full|storage.*exhausted)"
    
  - name: "Network Connectivity"
    description: "Network connectivity issues"
    severity: "high"
    directory: "."
    files: ".*\\.log$"
    pattern: "(?i)(network.*unreachable|connection.*timeout|dns.*resolution.*failed)"
```

### Rule Testing

#### Validation

Test rules before deployment:

```bash
# Create test rule file
cat > test-rules.yaml << EOF
rules:
  - name: "Test Rule"
    description: "Test pattern matching"
    severity: "low"
    directory: "."
    files: ".*\\.log$"
    pattern: "test.*pattern"
EOF

# Test with sample data
echo "test pattern found" > test.log
./aap-insight analyze-logs -d . -c file://test-rules.yaml
```

#### Debug Mode

Use verbose mode to understand rule matching:

```bash
./aap-insight analyze-logs -d /path/to/logs -c custom-rules.yaml --verbose
```

### Performance Tuning

#### Rule Optimization

1. **Specific Directory Patterns**: Use specific paths instead of `"."` when possible
2. **Targeted File Patterns**: Use specific file patterns to reduce search scope
3. **Efficient Regex**: Optimize regular expressions for performance
4. **Severity Ordering**: Critical rules are processed first

#### Example Optimized Rules

```yaml
rules:
  # Good - Specific directory and file pattern
  - name: "Controller Errors"
    directory: "namespaces/aap/pods"
    files: "automation-controller-.*\\.log$"
    pattern: "(?i)ERROR.*controller"
    
  # Avoid - Too broad, will scan everything
  - name: "General Errors"  
    directory: "."
    files: ".*$"
    pattern: "error"
```

### Configuration Management

#### Version Control

Store custom rules in version control:

```bash
git clone https://github.com/company/aap-insight-rules.git
./aap-insight analyze-logs -d /path/to/logs -c file://aap-insight-rules/production.yaml
```

#### Rule Inheritance

Combine multiple rule sets:

```yaml
# base-rules.yaml
rules:
  - name: "Base Critical Error"
    severity: "critical"
    # ... base rule definition

# environment-rules.yaml  
rules:
  - name: "Environment Specific Error"
    severity: "high" 
    # ... environment-specific rule
```

#### Dynamic Configuration

Use configuration management tools:

```bash
# Ansible playbook example
- name: Deploy aap-insight rules
  get_url:
    url: "{{ aap_insight_rules_url }}"
    dest: /etc/aap-insight/rules.yaml
    
- name: Run analysis
  command: >
    aap-insight analyze-logs
    -d {{ must_gather_path }}
    -c file:///etc/aap-insight/rules.yaml
```

## Security Considerations

### Rule Sources

- **HTTPS Only**: Use HTTPS URLs for remote rule configurations
- **Certificate Validation**: Ensure proper TLS certificate validation
- **Access Control**: Restrict access to rule configuration files
- **Content Validation**: Validate rule content before deployment

### Sensitive Data

- **Log Privacy**: Be aware that rules may match sensitive information
- **Pattern Safety**: Avoid regex patterns that could expose secrets
- **Output Filtering**: Consider output redaction for sensitive environments

### Example Secure Configuration

```yaml
# Avoid patterns that might match secrets
rules:
  - name: "Authentication Error"
    # Good - matches error type without exposing tokens
    pattern: "(?i)authentication.*failed"
    # Avoid - might capture actual tokens
    # pattern: "token.*([a-zA-Z0-9]+).*invalid"
```

## Troubleshooting Configuration

### Common Issues

#### Rule Loading Failures

```bash
# Check rule file accessibility
curl -I https://example.com/rules.yaml

# Validate YAML syntax  
python -c "import yaml; yaml.safe_load(open('rules.yaml'))"

# Test with minimal rule set
./aap-insight analyze-logs -d /path/to/logs -c minimal-rules.yaml --verbose
```

#### Pattern Matching Issues

```bash
# Test regex patterns independently
echo "test log line" | grep -P "your.*pattern"

# Use verbose mode to see pattern matching
./aap-insight analyze-logs -d /path/to/logs --verbose
```

#### Performance Problems

```bash
# Monitor resource usage
time ./aap-insight analyze-logs -d /path/to/logs -c rules.yaml

# Test with reduced rule set
./aap-insight analyze-logs -d /path/to/logs -c critical-only-rules.yaml
```

### Debugging Tools

#### Rule Validation Script

```bash
#!/bin/bash
# validate-rules.sh
RULES_FILE="$1"

# Check YAML syntax
python -c "import yaml; yaml.safe_load(open('$RULES_FILE'))" || exit 1

# Check required fields
python -c "
import yaml
rules = yaml.safe_load(open('$RULES_FILE'))
for rule in rules['rules']:
    required = ['name', 'description', 'severity', 'directory', 'files', 'pattern']
    for field in required:
        assert field in rule, f'Missing {field} in rule {rule.get(\"name\", \"unknown\")}'
print('Validation passed')
"
```

#### Performance Testing

```bash
#!/bin/bash
# benchmark-rules.sh
RULES_FILE="$1"
TEST_DIR="$2"

echo "Testing rule performance..."
time ./aap-insight analyze-logs -d "$TEST_DIR" -c "$RULES_FILE" > /dev/null

echo "Memory usage:"
/usr/bin/time -v ./aap-insight analyze-logs -d "$TEST_DIR" -c "$RULES_FILE" > /dev/null
```