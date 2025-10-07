# Development Guide

## Development Environment Setup

### Prerequisites

- Go 1.22 or later
- Git
- Make (optional, for build automation)
- golangci-lint (for code quality)
- gofumpt (for code formatting)

### Repository Setup

```bash
# Clone the repository
git clone https://github.com/castawayegr/aap-insight
cd aap-insight

# Install development dependencies
make tools

# Build the application
make build
```

### Development Dependencies

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Install gofumpt for code formatting
go install mvdan.cc/gofumpt@latest

# Install goimports for import management
go install golang.org/x/tools/cmd/goimports@latest
```

## Project Structure

```
aap-insight/
├── cmd/                          # Command-line interface
│   ├── root.go                   # Main CLI commands and flags
│   └── root_test.go             # CLI tests
├── pkg/                         # Public packages
│   ├── analysis/                # Core analysis logic
│   │   ├── analyzer.go          # Rule-based analysis engine
│   │   ├── mustgather.go        # Must-gather path resolution
│   │   ├── errors.go            # Error handling
│   │   └── *_test.go           # Unit tests
│   ├── commands/                # Command handlers
│   │   ├── analyze.go           # analyze-logs command
│   │   ├── extract.go           # extract-logs command
│   │   ├── group.go             # group-logs command
│   │   ├── inspect.go           # inspect-cluster command
│   │   ├── web.go               # analyze-web command
│   │   └── *_test.go           # Unit tests
│   ├── extraction/              # Traceback extraction
│   │   ├── extractor.go         # Python traceback extraction logic
│   │   └── *_test.go           # Unit tests
│   ├── grouping/                # Log grouping by job ID
│   │   ├── grouper.go           # Job-based log grouping logic
│   │   └── *_test.go           # Unit tests
│   ├── rules/                   # Rule loading and management
│   │   ├── loader.go            # Rule configuration loading
│   │   ├── rules.go             # Rule structures and validation
│   │   └── *_test.go           # Unit tests
│   ├── utils/                   # Utility functions
│   │   ├── timestamp.go         # Timestamp parsing
│   │   ├── spinner.go           # Progress spinner
│   │   ├── glob.go              # File pattern matching
│   │   ├── logger.go            # Logging utilities
│   │   └── *_test.go           # Unit tests
│   └── testutil/                # Testing utilities
│       └── helpers.go           # Test helper functions
├── internal/                    # Private packages
│   └── rules/                   # Embedded rule definitions
│       ├── baseline_troubleshooting_rules.yaml
│       ├── embed.go             # Go embed directives
│       └── embed_test.go        # Embed tests
├── main.go                      # Application entry point
├── main_test.go                 # Main tests
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
├── Makefile                     # Build automation
├── scripts/                     # Build and utility scripts
│   └── pre-push-check.sh        # Pre-push validation
└── docs/                        # Documentation
```

## Architecture Overview

### Core Components

#### 1. Command Layer (`cmd/`)
- **Purpose**: CLI interface and flag handling
- **Key Files**: `root.go` - defines all commands and their flags
- **Responsibilities**: 
  - Argument parsing and validation
  - Command routing
  - Output formatting coordination

#### 2. Analysis Package (`pkg/analysis/`)
- **Purpose**: Core rule-based log analysis engine
- **Key Files**:
  - `analyzer.go` - Rule-based pattern matching engine
  - `mustgather.go` - Must-gather directory detection and path resolution
  - `errors.go` - Error handling and definitions
- **Responsibilities**:
  - File system traversal with concurrent processing
  - Rule-based pattern matching and data extraction
  - Must-gather directory auto-detection

#### 3. Commands Package (`pkg/commands/`)
- **Purpose**: Command handler implementations
- **Key Files**:
  - `analyze.go` - analyze-logs command handler
  - `extract.go` - extract-logs command handler
  - `group.go` - group-logs command handler
  - `inspect.go` - inspect-cluster command handler
  - `web.go` - analyze-web command handler
- **Responsibilities**:
  - Command execution logic
  - Configuration handling
  - Result formatting and display

#### 4. Extraction Package (`pkg/extraction/`)
- **Purpose**: Python traceback extraction from logs
- **Key Files**:
  - `extractor.go` - Traceback parsing and deduplication
- **Responsibilities**:
  - Python traceback detection and extraction
  - Traceback deduplication with frequency counting
  - Date-based filtering

#### 5. Grouping Package (`pkg/grouping/`)
- **Purpose**: Job-based log grouping
- **Key Files**:
  - `grouper.go` - Job ID grouping and timeline analysis
- **Responsibilities**:
  - Job ID extraction from log lines
  - Grouping logs by automation job ID
  - Timeline-based breakdown and statistics

#### 6. Rules Package (`pkg/rules/`)
- **Purpose**: Rule configuration and loading
- **Key Files**:
  - `loader.go` - Configuration loading from URLs/files
  - `rules.go` - Rule data structures and validation
- **Responsibilities**:
  - Rule parsing and validation
  - Remote configuration fetching
  - Rule compilation for performance

#### 7. Utils Package (`pkg/utils/`)
- **Purpose**: Shared utility functions
- **Key Files**:
  - `timestamp.go` - Timestamp parsing from log lines
  - `spinner.go` - Progress spinner for user feedback
  - `glob.go` - File pattern matching utilities
  - `logger.go` - Logging utilities
- **Responsibilities**:
  - Common utilities shared across packages
  - User interface helpers
  - File system utilities

#### 8. Internal Rules (`internal/rules/`)
- **Purpose**: Embedded default troubleshooting rules
- **Key Files**:
  - `baseline_troubleshooting_rules.yaml` - Default rule definitions
  - `embed.go` - Go embed directives for including YAML in binary
- **Responsibilities**:
  - Providing default troubleshooting patterns
  - Embedded resource management

### Data Flow

```
CLI Input → Command Router → Analyzer → File Scanner → Pattern Matcher → Results Aggregator → Output Formatter
```

1. **Input Processing**: CLI parses arguments and flags
2. **Configuration Loading**: Rules loaded from embedded or external sources
3. **File Discovery**: Concurrent file system traversal
4. **Pattern Matching**: Regex-based content analysis
5. **Result Aggregation**: Collection and sorting of matches
6. **Output Generation**: Formatted results with statistics

## Development Workflow

### Setting Up Your Development Environment

```bash
# Create development branch
git checkout -b feature/new-functionality

# Install development tools
make tools

# Run tests to ensure environment is working
make test
```

### Code Style and Standards

#### Go Conventions

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofumpt` for consistent formatting
- Follow standard Go naming conventions
- Write self-documenting code with clear variable names

#### Code Formatting

```bash
# Format code
make fmt

# Run linters
make lint

# Run both formatting and linting
make quality
```

#### Testing Standards

- Write unit tests for all public functions
- Use table-driven tests for multiple test cases
- Mock external dependencies
- Aim for >80% code coverage

```go
// Example table-driven test
func TestParseTimestamp(t *testing.T) {
    tests := []struct {
        name      string
        input     string
        expected  time.Time
        expectErr bool
    }{
        {
            name:     "RFC3339 format",
            input:    "2024-01-15T10:30:15Z",
            expected: time.Date(2024, 1, 15, 10, 30, 15, 0, time.UTC),
        },
        // ... more test cases
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := parseTimestamp(tt.input)
            if tt.expectErr {
                assert.Error(t, err)
                return
            }
            assert.NoError(t, err)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

### Building and Testing

#### Build Commands

```bash
# Development build
make build

# Cross-platform builds for all supported platforms
make build-all

# Create release archives with all platform binaries
make release

# Clean build artifacts
make clean
```

#### Testing Commands

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run benchmarks
make bench

# Test specific package
go test ./pkg/analysis/...

# Run tests with verbose output
go test -v ./...
```

#### Quality Checks

```bash
# Run all quality checks (format, vet, lint, security, test, coverage)
make quality

# Individual checks
make fmt         # Code formatting
make lint        # Linting (golangci-lint)
make vet         # Go vet analysis
make sec         # Security scanning (gosec)

# Pre-commit and pre-push checks
make pre-commit  # Run all pre-commit checks
make pre-push    # Run working pre-push checks
```

## Adding New Features

### Adding a New Command

1. **Define Command Structure** in `cmd/root.go`:

```go
var newCmd = &cobra.Command{
    Use:   "new-command",
    Short: "Brief description of new command",
    Long:  `Detailed description of what the command does...`,
    Run:   runNewCommand,
}
```

2. **Add Command Flags** in `cmd/root.go`:

```go
// Add to init() function or setupNewCommandFlags()
func setupNewCommandFlags() {
    newCmd.Flags().StringVarP(&newParam, "param", "p", "default", "Parameter description")
}
```

3. **Implement Command Handler** in `pkg/commands/`:

```go
// new_command.go
package commands

type NewCommandConfig struct {
    Directory string
    Param     string
    // Add other configuration fields
}

type NewCommandHandler struct {
    config NewCommandConfig
}

func NewNewCommandHandler(config NewCommandConfig) *NewCommandHandler {
    return &NewCommandHandler{config: config}
}

func (h *NewCommandHandler) Execute(cmd *cobra.Command, args []string) error {
    // Implementation here
    return nil
}
```

4. **Wire Command in `cmd/root.go`**:

```go
// Add to init()
func runNewCommand(cmd *cobra.Command, args []string) {
    config := commands.NewCommandConfig{
        Directory: targetDirectory,
        Param:     newParam,
    }

    handler := commands.NewNewCommandHandler(config)
    if err := handler.Execute(cmd, args); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        ExitFunc(1)
    }
}

// Add command setup
func setupNewCommandFlags() {
    newCmd.Flags().StringVarP(&newParam, "param", "p", "default", "Parameter description")
}

// Add to setupCommands()
RootCmd.AddCommand(newCmd)
```

4. **Add Tests**:

```go
func TestRunNewCommand(t *testing.T) {
    // Test implementation
}
```

### Adding New Rules

1. **Update Rule Schema** in `pkg/rules/rules.go` if needed:

```go
type Rule struct {
    Name        string `yaml:"name"`
    Description string `yaml:"description"`
    // Add new fields as needed
    NewField    string `yaml:"new_field"`
}
```

2. **Update Rule Validation**:

```go
func (r *Rule) Validate() error {
    // Add validation for new fields
    if r.NewField == "" {
        return fmt.Errorf("new_field is required")
    }
    return nil
}
```

3. **Add to Default Rules** in `internal/rules/baseline_troubleshooting_rules.yaml`:

```yaml
rules:
  - name: "New Rule Name"
    description: "Description of what this rule detects"
    severity: "medium"
    directory: "."
    files: ".*\\.log$"
    pattern: "(?i)new.*pattern"
    new_field: "value"
```

### Adding New Analysis Types

1. **Create New Package** in `pkg/newanalysis/`:

```go
// analyzer.go
package newanalysis

import (
    "context"
    "sync"
)

type Config struct {
    Extensions  []string
    Concurrency int
    Verbose     bool
    // Additional config fields
}

type Engine struct {
    config Config
}

func NewEngine(config Config) *Engine {
    return &Engine{config: config}
}

func (e *Engine) Analyze(ctx context.Context, directory string) (<-chan Result, error) {
    resultsChan := make(chan Result, 100)

    go func() {
        defer close(resultsChan)
        // Implementation
    }()

    return resultsChan, nil
}

func (e *Engine) processFile(ctx context.Context, filePath string, results chan<- Result) {
    // File processing logic
}
```

2. **Define Result Structure**:

```go
// types.go
package newanalysis

type Result struct {
    FilePath    string
    LineNumber  int
    Content     string
    Timestamp   time.Time
    // Additional fields
}
```

3. **Create Command Handler** in `pkg/commands/`:

```go
// new_analysis.go
package commands

import "aap-insight/pkg/newanalysis"

type NewAnalysisConfig struct {
    Directory string
    // Additional config fields
}

type NewAnalysisHandler struct {
    config NewAnalysisConfig
}

func NewNewAnalysisHandler(config NewAnalysisConfig) *NewAnalysisHandler {
    return &NewAnalysisHandler{config: config}
}

func (h *NewAnalysisHandler) Execute(cmd *cobra.Command, args []string) error {
    engine := newanalysis.NewEngine(newanalysis.Config{
        // Map config
    })

    results, err := engine.Analyze(context.Background(), h.config.Directory)
    if err != nil {
        return err
    }

    // Process results
    for result := range results {
        // Display or process result
    }

    return nil
}
```

## Testing

### Unit Testing

#### Test File Organization

- Test files should be named `*_test.go`
- Place tests in the same package as the code being tested
- Use descriptive test function names: `TestFunctionName_Scenario`

#### Example Test Structure

```go
func TestAnalyzeWithVerbose_Success(t *testing.T) {
    // Setup
    ctx := context.Background()
    tempDir := t.TempDir()
    
    // Create test files
    testFile := filepath.Join(tempDir, "test.log")
    err := os.WriteFile(testFile, []byte("ERROR: test error"), 0644)
    require.NoError(t, err)
    
    // Create test rules
    rulesConfig := &rules.Config{
        Rules: []rules.Rule{
            {
                Name:      "Test Rule",
                Pattern:   "ERROR",
                Directory: ".",
                Files:     ".*\\.log$",
                Severity:  "high",
            },
        },
    }

    // Execute
    analysisConfig := analysis.Config{Verbose: false}
    engine := analysis.NewEngine(analysisConfig)
    resultsChan := engine.Analyze(ctx, tempDir, rulesConfig)
    
    // Collect results
    var results []MatchResult
    for result := range resultsChan {
        results = append(results, result)
    }
    
    // Verify
    require.Len(t, results, 1)
    assert.Equal(t, "Test Rule", results[0].RuleName)
    assert.Contains(t, results[0].LogSnippet, "ERROR: test error")
}
```

### Integration Testing

#### Test Data Setup

Create test data directories for integration tests:

```bash
mkdir -p testdata/sample-must-gather/{namespaces/aap/pods,logs}
echo "2024-01-15T10:30:15Z ERROR: Database connection failed" > testdata/sample-must-gather/logs/controller.log
echo "2024-01-15T10:30:15Z automation-job-123 started" >> testdata/sample-must-gather/logs/controller.log
```

#### Integration Test Example

```go
func TestEndToEndAnalysis(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }
    
    // Setup test directory
    testDir := "testdata/sample-must-gather"

    // Run analysis
    ctx := context.Background()
    rulesConfig := &rules.Config{/* test rules */}
    analysisConfig := analysis.Config{Verbose: false}
    engine := analysis.NewEngine(analysisConfig)
    results := engine.Analyze(ctx, testDir, rulesConfig)
    
    // Verify results
    var matches []MatchResult
    for match := range results {
        matches = append(matches, match)
    }
    
    assert.NotEmpty(t, matches)
}
```

### Benchmark Testing

```go
func BenchmarkAnalyze(b *testing.B) {
    // Setup
    ctx := context.Background()
    tempDir := b.TempDir()

    // Create test data
    for i := 0; i < 100; i++ {
        testFile := filepath.Join(tempDir, fmt.Sprintf("test%d.log", i))
        content := strings.Repeat("INFO: normal log line\nERROR: error line\n", 1000)
        os.WriteFile(testFile, []byte(content), 0644)
    }

    rulesConfig := &rules.Config{/* benchmark rules */}
    analysisConfig := analysis.Config{Verbose: false}

    // Benchmark
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        engine := analysis.NewEngine(analysisConfig)
        resultsChan := engine.Analyze(ctx, tempDir, rulesConfig)
        for range resultsChan {
            // Consume results
        }
    }
}
```

## Performance Optimization

### Profiling

#### CPU Profiling

```go
import _ "net/http/pprof"

func main() {
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    
    // Your application code
}
```

```bash
# Run application with profiling
go run -tags pprof main.go &

# Capture CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile

# Analyze in browser
go tool pprof -http=:8080 profile.pb.gz
```

#### Memory Profiling

```bash
# Capture memory profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Analyze memory allocations
go tool pprof -alloc_space http://localhost:6060/debug/pprof/heap
```

### Optimization Strategies

#### Concurrent Processing

```go
// Use worker pools for CPU-bound tasks
func processFilesWithWorkerPool(files []string, numWorkers int) {
    fileChan := make(chan string, len(files))
    resultsChan := make(chan Result, 100)
    
    // Start workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for file := range fileChan {
                result := processFile(file)
                resultsChan <- result
            }
        }()
    }
    
    // Send work
    for _, file := range files {
        fileChan <- file
    }
    close(fileChan)
    
    // Wait for completion
    go func() {
        wg.Wait()
        close(resultsChan)
    }()
    
    // Collect results
    for result := range resultsChan {
        // Handle result
    }
}
```

#### Memory Management

```go
// Use buffer pools for frequently allocated buffers
var bufferPool = sync.Pool{
    New: func() interface{} {
        buf := make([]byte, 64*1024) // 64KB buffer
        return &buf
    },
}

func getBuffer() *[]byte {
    return bufferPool.Get().(*[]byte)
}

func putBuffer(buf *[]byte) {
    bufferPool.Put(buf)
}
```

#### Regex Optimization

```go
// Compile regex patterns once
type CompiledRule struct {
    Rule
    Regexp          *regexp.Regexp
    DirectoryRegexp *regexp.Regexp
    FileRegexp      *regexp.Regexp
}

func compileRules(rules []Rule) ([]CompiledRule, error) {
    compiled := make([]CompiledRule, len(rules))
    for i, rule := range rules {
        var err error
        compiled[i].Rule = rule
        compiled[i].Regexp, err = regexp.Compile(rule.Pattern)
        if err != nil {
            return nil, fmt.Errorf("invalid pattern in rule %s: %w", rule.Name, err)
        }
        // Compile other patterns...
    }
    return compiled, nil
}
```

## Debugging

### Debug Build

```bash
# Build with debug symbols
go build -gcflags="all=-N -l" -o aap-insight-debug

# Run with delve debugger
dlv exec ./aap-insight-debug -- analyze-logs -d /path/to/logs
```

### Logging and Tracing

```go
import (
    "log"
    "os"
)

var debugLogger = log.New(os.Stderr, "DEBUG: ", log.LstdFlags|log.Lshortfile)

func debugLog(format string, args ...interface{}) {
    if os.Getenv("AAP_INSIGHT_DEBUG") == "true" {
        debugLogger.Printf(format, args...)
    }
}

// Usage
debugLog("Processing file: %s", filePath)
```

### Error Handling

```go
// Wrap errors with context
func processFile(filePath string) error {
    file, err := os.Open(filePath)
    if err != nil {
        return fmt.Errorf("failed to open file %s: %w", filePath, err)
    }
    defer file.Close()
    
    // Processing logic...
    if err := processContent(file); err != nil {
        return fmt.Errorf("failed to process content of %s: %w", filePath, err)
    }
    
    return nil
}
```

## Release Process

### Version Management

Version information is managed in the Makefile and injected at build time:

```makefile
# Makefile variables
VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Build flags inject version at compile time
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildTime=$(BUILD_TIME)
```

### Build Release

```bash
# Build binaries for all supported platforms
make build-all

# Create distribution packages with archives
make release

# Clean build artifacts
make clean
```

### Tagging Releases

```bash
# Create and push version tag
git tag -a v1.2.3 -m "Release version 1.2.3"
git push origin v1.2.3
```

## Contributing Guidelines

### Pull Request Process

1. **Create Feature Branch**: `git checkout -b feature/description`
2. **Implement Changes**: Follow coding standards and add tests
3. **Run Quality Checks**: `make quality`
4. **Update Documentation**: Update relevant docs
5. **Create Pull Request**: Include description and testing notes

### Code Review Checklist

- [ ] Code follows Go conventions and project style
- [ ] All tests pass and coverage is maintained
- [ ] Documentation is updated for new features
- [ ] Error handling is appropriate
- [ ] Performance impact is considered
- [ ] Security implications are reviewed

### Commit Message Format

```
type(scope): brief description

Detailed explanation of changes made, why they were necessary,
and any potential impact.

Fixes #123
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`