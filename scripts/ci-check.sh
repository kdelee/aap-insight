#!/bin/bash
# ci-check.sh - Run the exact same checks as GitHub CI locally
# This script mimics the GitHub workflow steps exactly

set -e

echo "🚀 Running GitHub CI checks locally..."
echo "======================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_step() {
    echo -e "${BLUE}🔄 $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Step 1: Check Go version (matches CI)
print_step "Checking Go version..."
go_version=$(go version | grep -o 'go[0-9]\+\.[0-9]\+' | head -1)
echo "Local Go version: $go_version"
echo "CI uses: go1.22"
if [[ ! "$go_version" =~ go1\.2[2-9] ]]; then
    print_warning "Go version mismatch. CI uses go1.22, you have $go_version"
fi

# Step 2: Download dependencies (matches CI)
print_step "Installing dependencies..."
if ! go mod download; then
    print_error "Failed to download dependencies"
    exit 1
fi
print_success "Dependencies downloaded"

# Step 3: Run golangci-lint (EXACT match with CI)
print_step "Running golangci-lint (exact GitHub CI match)..."
GOLANGCI_LINT=""
if command -v golangci-lint &> /dev/null; then
    GOLANGCI_LINT="golangci-lint"
elif [ -x "/home/wideawake/go/bin/golangci-lint" ]; then
    GOLANGCI_LINT="/home/wideawake/go/bin/golangci-lint"
elif [ -x "$HOME/go/bin/golangci-lint" ]; then
    GOLANGCI_LINT="$HOME/go/bin/golangci-lint"
fi

if [ -z "$GOLANGCI_LINT" ]; then
    print_error "golangci-lint not found!"
    echo "Install with: make lint-install"
    echo "Or manually: go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.60.3"
    exit 1
fi

# Check golangci-lint version
lint_version=$($GOLANGCI_LINT version 2>/dev/null | grep -o 'v[0-9]\+\.[0-9]\+\.[0-9]\+' | head -1)
echo "Local golangci-lint version: $lint_version"
echo "CI uses: v1.60.3"
if [[ "$lint_version" != "v1.60.3" ]]; then
    print_warning "golangci-lint version mismatch. CI uses v1.60.3, you have $lint_version"
fi

# Run the exact same command as CI
echo "Running: golangci-lint run --timeout=10m"
if ! $GOLANGCI_LINT run --timeout=10m; then
    print_error "golangci-lint failed (same as it would in CI)"
    exit 1
fi
print_success "golangci-lint passed"

# Step 4: Run tests (matches CI)
print_step "Running unit tests..."
if ! go test -v -coverprofile=coverage.out ./...; then
    print_error "Tests failed"
    exit 1
fi
print_success "All tests passed"

# Final summary
echo "======================================="
print_success "All GitHub CI checks passed locally! 🎉"
echo ""
echo "Your code should pass the GitHub workflow."
echo "You can now safely push your changes."