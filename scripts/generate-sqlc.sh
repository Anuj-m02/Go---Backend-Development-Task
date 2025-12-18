#!/bin/bash

# Script to generate SQLC code
# Make sure sqlc is installed: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

echo "Generating SQLC code..."
sqlc generate

if [ $? -eq 0 ]; then
    echo "SQLC code generated successfully!"
else
    echo "Error generating SQLC code. Make sure sqlc is installed."
    exit 1
fi

