#!/bin/bash
# Example working process - untuk testing logging

echo "✅ Process started successfully"
echo "PID: $$"
echo "Working directory: $(pwd)"

counter=0
while true; do
    counter=$((counter + 1))
    echo "[INFO] Heartbeat $counter at $(date '+%H:%M:%S')"
    
    if [ $((counter % 5)) -eq 0 ]; then
        echo "[DEBUG] Debug message every 5 iterations"
    fi
    
    if [ $((counter % 10)) -eq 0 ]; then
        echo "[WARN] Warning: Counter reached $counter" >&2
    fi
    
    sleep 2
done
