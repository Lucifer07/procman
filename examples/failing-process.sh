#!/bin/bash
# Example process that will fail - untuk testing logging

echo "Starting failing process..."
echo "Current directory: $(pwd)"
echo "User: $(whoami)"

# Simulate some work
for i in {1..3}; do
    echo "Working... iteration $i"
    sleep 1
done

# Write to stderr
echo "WARNING: Something is not right!" >&2
echo "ERROR: Critical error occurred!" >&2

# Exit with error code
echo "Process is about to fail..."
exit 1
