#!/bin/bash
# pre-push-check.sh - Simple, working pre-push checks
# This script runs basic checks that should catch most CI failures

set -e

echo "🔍 Pre-push checks..."
echo "===================="

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

print_step() { echo -e "${BLUE}🔄 $1${NC}"; }
print_success() { echo -e "${GREEN}✅ $1${NC}"; }
print_warning() { echo -e "${YELLOW}⚠️  $1${NC}"; }
print_error() { echo -e "${RED}❌ $1${NC}"; }

# Basic compilation check
print_step "Checking compilation..."
if ! go build . > /dev/null 2>&1; then
    print_error "Code does not compile!"
    exit 1
fi
print_success "Code compiles"

# Run tests
print_step "Running tests..."
if ! go test ./... > /dev/null 2>&1; then
    print_error "Tests failed!"
    echo "Run 'go test ./...' to see details"
    exit 1
fi
print_success "Tests pass"

# Go vet
print_step "Running go vet..."
if ! go vet ./... > /dev/null 2>&1; then
    print_error "go vet failed!"
    echo "Run 'go vet ./...' to see details"
    exit 1
fi
print_success "go vet passes"

# Format check
print_step "Checking formatting..."
unformatted=$(gofmt -l . 2>/dev/null | grep -v vendor || true)
if [ -n "$unformatted" ]; then
    print_warning "Code needs formatting:"
    echo "$unformatted"
    echo "Run: go fmt ./..."
else
    print_success "Code is formatted"
fi

# Module check
print_step "Checking go modules..."
if ! go mod tidy -diff > /dev/null 2>&1; then
    print_warning "go.mod needs tidying"
    echo "Run: go mod tidy"
else
    print_success "go.mod is tidy"
fi

echo "===================="
if [ -n "$unformatted" ]; then
    print_warning "Ready to push (but fix formatting first)"
    echo "Run: go fmt ./..."
else
    print_success "Ready to push! 🚀"
fi