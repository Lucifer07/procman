#!/bin/bash
# Simple test process that outputs logs periodically

echo "Test process started at $(date)"
echo "PID: $$"

counter=0
while true; do
    counter=$((counter + 1))
    echo "[INFO] Iteration $counter at $(date)"
    
    if [ $((counter % 5)) -eq 0 ]; then
        echo "[WARN] Warning message every 5 iterations" >&2
    fi
    
    if [ $counter -eq 20 ]; then
        echo "[ERROR] Simulating error condition" >&2
        exit 1
    fi
    
    sleep 2
done
