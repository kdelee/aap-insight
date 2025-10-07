# Command Reference

## Global Options

All commands support these global options:

- `-d, --directory string`: Target directory for recursive search (required)
- `-h, --help`: Show help information

### Command-Specific Configuration

- `analyze-logs` supports `-c, --config` flag for custom configuration files
- `analyze-web` supports `-T, --time-range` for filtering traffic by time periods
- `inspect-cluster` provides comprehensive cluster analysis with severity-based insights

## analyze-logs

Analyzes logs using predefined troubleshooting rules to identify known issues. Automatically detects and processes AAP must-gather directories.

### Syntax

```bash
aap-insight analyze-logs -d <directory> [-c <url>] [--verbose] [--chronological] [--severities <list>] [--tags <list>]
```

### Options

- `-c, --config string`: URL to custom configuration file
- `-v, --verbose`: Enable verbose output showing search patterns
- `-t, --chronological`: Display all matched logs in chronological order instead of grouping by rule
- `-s, --severities strings`: Filter rules by severity levels (critical, high, medium, low). Comma-separated list.
- `--tags strings`: Filter rules by category tags (database, connectivity, pod, etc.). Comma-separated list.
- `-l, --list-tags`: List all available tags from the rules and exit (does not require --directory)

### Examples

```bash
# Basic analysis with embedded rules (auto-detects must-gather structure)
./aap-insight analyze-logs -d /path/to/must-gather

# Process multiple must-gather directories automatically
./aap-insight analyze-logs -d /path/to/directory-with-multiple-must-gathers

# Analysis with custom rules
./aap-insight analyze-logs -d /path/to/must-gather -c https://example.com/rules.yaml

# Verbose analysis showing search patterns
./aap-insight analyze-logs -d /path/to/must-gather --verbose

# Focus on only critical and high severity issues
./aap-insight analyze-logs -d /path/to/must-gather -s critical,high

# Show only critical severity rules
./aap-insight analyze-logs -d /path/to/must-gather -s critical

# Chronological display of medium and low severity rules
./aap-insight analyze-logs -d /path/to/must-gather -s medium,low --chronological

# Filter by category tags
./aap-insight analyze-logs -d /path/to/must-gather --tags database

# Combine tags with severity filtering
./aap-insight analyze-logs -d /path/to/must-gather --tags database,connectivity -s critical,high

# List all available tags (doesn't require directory)
./aap-insight analyze-logs --list-tags
./aap-insight analyze-logs -l

# List tags from custom config file
./aap-insight analyze-logs --list-tags -c custom-rules.yaml
```

### Output Format

The command outputs:
1. Search parameters and rule loading status
2. Analysis progress indicators
3. Results sorted by severity (Critical → High → Medium → Low)
4. Summary statistics

### Rule Matching

Rules match based on:
- **Directory patterns**: Regex patterns for directory matching
- **File patterns**: Regex patterns for file name matching
- **Content patterns**: Regex patterns for log line content
- **Severity levels**: Critical, High, Medium, Low
- **Category tags**: database, connectivity, pod, operator, job-execution, etc.

### Tag-Based Filtering

Use the `--tags` flag to focus analysis on specific categories:
- **database**: PostgreSQL and database-related issues
- **connectivity**: Network connectivity and communication issues
- **pod**: Pod lifecycle and container issues
- **operator**: Operator-related issues
- **job-execution**: Job execution and task issues
- **ssl/tls**: Certificate and encryption issues
- And more... (use `list-rule-tags` to see all available tags)

### Performance Notes

- Uses concurrent processing for better performance
- **Tag/severity filtering happens before analysis** - only runs the filtered subset of rules for significant performance gains
- Memory usage scales with number of rules and log file sizes
- Processing time depends on directory size and rule complexity
- Using `--tags` or `--severities` filters dramatically reduces analysis time by running fewer rules

## extract-logs

Extracts and analyzes Python tracebacks from log files with deduplication and summarization.

### Syntax

```bash
aap-insight extract-logs -d <directory> [options]
```

### Options

- `-e, --extensions strings`: File extensions to search (default: [.log, .txt])
- `-f, --exclude-strings strings`: Filter out tracebacks containing specific strings
- `-s, --start-date string`: Start date for filtering (YYYY-MM-DD)
- `-n, --end-date string`: End date for filtering (YYYY-MM-DD)
- `-o, --output-file string`: Save results to file
- `-c, --concurrency int`: Number of concurrent processors (default: 4)
- `-m, --min-matches int`: Show only tracebacks that occur at least this many times

### Examples

```bash
# Basic traceback extraction (auto-detects must-gather structure)
./aap-insight extract-logs -d /path/to/must-gather

# Extract from specific file types
./aap-insight extract-logs -d /path/to/logs -e .log,.txt,.out

# Filter by date range
./aap-insight extract-logs -d /path/to/logs -s 2024-01-01 -n 2024-01-31

# Exclude specific error types
./aap-insight extract-logs -d /path/to/logs -f "KeyError,ValueError"

# Show only frequent tracebacks (5+ occurrences)
./aap-insight extract-logs -d /path/to/logs -m 5

# Save results to file
./aap-insight extract-logs -d /path/to/logs -o tracebacks.txt

# High concurrency processing
./aap-insight extract-logs -d /path/to/logs -c 8
```

### Output Format

1. **Search Parameters**: Directory, extensions, filters applied
2. **Summary Header**: Total and unique traceback counts
3. **Grouped Results**: Tracebacks grouped by canonical content
4. **Occurrence Details**: Count and file locations for each group
5. **Sample Content**: First variant of each traceback type

### Traceback Processing

- **Deduplication**: Similar tracebacks are grouped together
- **Canonicalization**: Timestamps and variable data removed for comparison
- **Variant Tracking**: Different stack traces for same error type
- **File Mapping**: Shows which files contain each traceback

## analyze-web

Analyzes HTTP traffic from AAP web container logs for detailed troubleshooting insights. Provides WHO, WHAT, HOW MANY analysis with timeline-based reporting.

### Syntax

```bash
aap-insight analyze-web -d <directory> [options]
```

### Options

- `-u, --users`: Show detailed user activity analysis with IPs and user agents
- `-e, --endpoints`: Show API endpoint usage analysis
- `-t, --timeline`: Show timeline-based traffic analysis
- `-r, --errors`: Show error analysis (4xx, 5xx responses)
- `-a, --all`: Show all available analysis (users, endpoints, timeline, errors)
- `-f, --format string`: Output format (text, json) (default: "text")
- `-T, --time-range string`: Time range filter (YYYY-MM-DD or YYYY-MM-DD:HH:MM)

### Examples

```bash
# Basic web traffic analysis (shows summary, HTTP methods, status codes, performance)
./aap-insight analyze-web -d /path/to/must-gather

# Comprehensive analysis with all report types
./aap-insight analyze-web -d /path/to/must-gather --all

# Focus on user activity and API endpoint usage
./aap-insight analyze-web -d /path/to/must-gather --users --endpoints

# Analyze errors and timeline patterns
./aap-insight analyze-web -d /path/to/must-gather --errors --timeline

# Filter to specific date
./aap-insight analyze-web -d /path/to/must-gather --time-range "2025-08-18"

# Filter to specific time period
./aap-insight analyze-web -d /path/to/must-gather --time-range "2025-08-18:15:30"

# Show only user activity
./aap-insight analyze-web -d /path/to/must-gather -u

# Show only error analysis
./aap-insight analyze-web -d /path/to/must-gather -r
```

### Output Sections

**Always Shown:**
- 🌐 **Web Traffic Summary**: Total requests, unique users/endpoints/IPs, time span, most active hour
- 📊 **HTTP Methods**: GET, POST, OPTIONS breakdown with percentages
- 📈 **Status Codes**: Success/Error categorization with emojis and percentages
- ⚡ **Performance Metrics**: Response sizes, bytes transferred, requests/second

**Optional Analysis (with flags):**
- 👥 **User Traffic Analysis** (`--users`): Top users by activity with detailed patterns
- 🔗 **Endpoint Usage Analysis** (`--endpoints`): API endpoints ranked by usage and error rates
- 📅 **Traffic Timeline** (`--timeline`): Hour-by-hour activity patterns with error rate percentages
- ❌ **Error Analysis** (`--errors`): Detailed 4xx/5xx response breakdown

### Traffic Timeline Format

When using `--timeline`, the output shows hourly traffic patterns:
```
📅 Traffic Timeline
===================
2025-09-10 08:00: 61809 requests, 2327 errors (3.8%)
2025-09-10 09:00: 61649 requests, 2297 errors (3.7%)
```

**Format Explanation:**
- **61809 requests**: Total HTTP requests in that hour
- **2327 errors**: Number of 4xx and 5xx error responses
- **(3.8%)**: Error rate percentage (errors ÷ total requests × 100)

**Error Rate Interpretation:**
- **Low rates (0-5%)**: Healthy system performance
- **Medium rates (5-15%)**: Potential issues or maintenance
- **High rates (15%+)**: System problems requiring investigation

### Key Features

- **WHO Analysis**: User activity patterns, source IPs, user agents, request distribution
- **WHAT Analysis**: HTTP methods, status codes, API endpoints, error patterns
- **HOW MANY Analysis**: Request counts, timeline data, performance metrics
- **Time Filtering**: Focus analysis on specific dates or time periods
- **Multiple Formats**: Support for different must-gather directory structures
- **Performance Insights**: Response size analysis, bandwidth usage, traffic patterns

## inspect-cluster

Provides comprehensive cluster inspection for troubleshooting AAP deployments with severity-based insights.

### Syntax

```bash
aap-insight inspect-cluster -d <directory> [options]
```

### Options

- `-j, --jobs`: Show job execution analysis

### Examples

```bash
# Basic cluster inspection (always shows summary and troubleshooting insights)
./aap-insight inspect-cluster -d /path/to/must-gather

# Include job execution analysis
./aap-insight inspect-cluster -d /path/to/must-gather --jobs

# Short flag for job execution analysis
./aap-insight inspect-cluster -d /path/to/must-gather -j
```

### Output Sections

**Always Shown:**
- 📊 **Cluster Summary**: Instance name, namespace, route host, version, replica status
- 🔍 **Troubleshooting Insights**: Severity-categorized issues with actionable suggestions
- 📦 **Resources**: Deployment and service status with replica information

**Optional Analysis (with flags):**
- 🔧 **Recent Jobs** (`--jobs` or `-j`): Job execution timeline with status indicators

### Key Features

- **Cluster Health Overview**: Instance configuration, version info, component status
- **Severity-Based Insights**: Critical, High, Medium, Low categorized issues
- **Actionable Recommendations**: Specific troubleshooting suggestions
- **Resource Analysis**: Deployment status, replica mismatches, service health (always shown)
- **Job Execution Timeline**: Recent automation job status and patterns (optional with `-j` flag)

## group-logs

Groups log entries by automation job IDs with timeline analysis and statistical summaries. Always shows full log entries without sampling.

### Syntax

```bash
aap-insight group-logs -d <directory> [options]
```

### Options

- `-e, --extensions strings`: File extensions to search (default: [.log])
- `-v, --verbose`: Enable detailed output during processing
- `-m, --minimum-lines int`: Minimum entries per group (default: 2)
- `-D, --date-filter string`: Filter to specific date (YYYY-MM-DD). Also shows minute-by-minute breakdown for that date
- `-a, --include-all-jobs`: Search for 'job' patterns instead of 'automation-job'
- `-j, --job-id string`: Filter for specific automation job ID
- `-f, --exclude-strings strings`: Filter out lines containing specific strings (case-insensitive)
- `-i, --include-strings strings`: Filter to only lines containing specific strings (case-insensitive)
- `-c, --concurrency int`: Number of concurrent processors (default: 4)

### Examples

```bash
# Basic job grouping (always shows full logs, auto-detects must-gather)
./aap-insight group-logs -d /path/to/must-gather

# Filter to specific date (automatically includes minute-by-minute breakdown)
./aap-insight group-logs -d /path/to/logs -D 2024-01-15

# Include all job patterns (not just automation-job)
./aap-insight group-logs -d /path/to/logs --include-all-jobs

# Filter for specific job ID
./aap-insight group-logs -d /path/to/logs -j 12345

# Combine date filter with job ID filter
./aap-insight group-logs -d /path/to/logs -D 2024-01-15 -j 12345

# Exclude debug messages (case-insensitive)
./aap-insight group-logs -d /path/to/logs -f "DEBUG,TRACE"

# Include only error and warning messages (case-insensitive)
./aap-insight group-logs -d /path/to/logs -i "ERROR,WARNING"

# Combine include and exclude filters
./aap-insight group-logs -d /path/to/logs -i "automation-job" -f "DEBUG,TRACE"

# Combine job ID filter with other filters
./aap-insight group-logs -d /path/to/logs -j 12345 -i "error,warning"

# Require minimum 5 entries per group
./aap-insight group-logs -d /path/to/logs -m 5

# Verbose processing output
./aap-insight group-logs -d /path/to/logs --verbose
```

### Output Format

1. **Search Parameters**: Directory, pattern, extensions, filters
2. **Job Groups**: Each job with entry count and timeline
3. **Summary Statistics**: Total groups, entries, time ranges
4. **Daily Breakdown**: Job counts per day
5. **Minute Breakdown**: Entry counts per minute (if requested)

### Job Pattern Matching

- **Default Pattern**: `automation-job-*` (matches automation-job-123, automation-job-abc, etc.)
- **All Jobs Pattern**: `job-*` (matches job-123, automation-job-456, etc.)
- **Flexible Matching**: Handles various job ID formats and separators

### Timeline Analysis

- **Chronological Sorting**: All entries sorted by timestamp within each group
- **Time Range Reporting**: First and last timestamps for each job
- **Daily Statistics**: Count of unique jobs per day
- **Minute Resolution**: Detailed breakdown for specific dates

## export-rules

Exports the embedded troubleshooting rules in YAML format for inspection or customization.

### Syntax

```bash
aap-insight export-rules [-o <file>]
```

### Options

- `-o, --output string`: Output file path (default: stdout)

### Examples

```bash
# View all embedded rules in terminal
./aap-insight export-rules

# Save rules to file for customization
./aap-insight export-rules -o custom-rules.yaml

# Use custom rules for analysis
./aap-insight export-rules -o my-rules.yaml
./aap-insight analyze-logs -d /path/to/logs -c my-rules.yaml
```

### Output Format

The command outputs all embedded troubleshooting rules in YAML format, showing:
1. **Rule definitions**: Name, description, severity, patterns
2. **Directory patterns**: Regex patterns for directory matching
3. **File patterns**: Regex patterns for file name matching
4. **Content patterns**: Regex patterns for log content matching

### Use Cases

- **Rule inspection**: View all built-in troubleshooting rules
- **Custom configuration**: Create custom rule files based on embedded rules
- **Rule documentation**: Generate rule reference documentation
- **Configuration management**: Export rules for version control
