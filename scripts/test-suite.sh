#!/bin/bash
# Automated test suite for ProcMan

set -e

echo "🧪 Starting ProcMan test suite..."

# Build
echo "📦 Building..."
make build

# Start server
echo "🚀 Starting server..."
./procman &
SERVER_PID=$!
sleep 3

# Test 1: Health check
echo "Test 1: Health check"
if curl -f -u admin:admin http://localhost:8080/ > /dev/null 2>&1; then
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 2: API endpoints
echo "Test 2: API endpoints"
if curl -f -u admin:admin http://localhost:8080/api/processes > /dev/null 2>&1 && \
   curl -f -u admin:admin http://localhost:8080/api/system/metrics > /dev/null 2>&1; then
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 3: Create process
echo "Test 3: Create process"
RESPONSE=$(curl -s -u admin:admin -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"name":"test","command":"sleep 10","autorestart":false,"max_restarts":3}')
if echo "$RESPONSE" | grep -q "test"; then
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 4: Start process
echo "Test 4: Start process"
if curl -s -u admin:admin -X POST http://localhost:8080/api/process/start \
  -H "Content-Type: application/json" \
  -d '{"id":1}' > /dev/null 2>&1; then
    sleep 2
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 5: Check process is running
echo "Test 5: Verify process running"
PROCESSES=$(curl -s -u admin:admin http://localhost:8080/api/processes)
if echo "$PROCESSES" | grep -q "running"; then
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 6: Stop process
echo "Test 6: Stop process"
if curl -s -u admin:admin -X POST http://localhost:8080/api/process/stop \
  -H "Content-Type: application/json" \
  -d '{"id":1}' > /dev/null 2>&1; then
    sleep 1
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Test 7: Get logs
echo "Test 7: Get process logs"
if curl -s -u admin:admin "http://localhost:8080/api/process/1/logs?limit=10" > /dev/null 2>&1; then
    echo "✅ Passed"
else
    echo "❌ Failed"
    kill $SERVER_PID
    exit 1
fi

# Cleanup
echo "🧹 Cleaning up..."
kill $SERVER_PID
sleep 1
rm -f procman.db

echo ""
echo "✅ All tests passed!"
echo "🎉 ProcMan is working correctly!"
