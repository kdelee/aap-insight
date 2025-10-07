#!/bin/bash
# Script to install development tools for aap-insight

set -e

echo "🔧 Installing development tools for aap-insight..."

# Install golangci-lint
echo "📦 Installing golangci-lint..."
if ! command -v golangci-lint &> /dev/null; then
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
    echo "✅ golangci-lint installed"
else
    echo "✅ golangci-lint already installed"
fi

echo ""
echo "🎉 All development tools installed!"
echo ""
echo "You can now run:"
echo "  make lint      - Run linting"
echo "  make sec       - Run security checks"
echo "  make quality   - Run all quality checks"
echo ""
