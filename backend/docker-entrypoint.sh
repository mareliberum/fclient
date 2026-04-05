#!/bin/sh

echo "=== Transport Card API starting ==="

# Generate SSL certificate if not present
/usr/local/bin/generate-cert.sh

mkdir -p /data

# Test nginx config before starting
echo "Testing nginx configuration..."
nginx -t 2>&1
if [ $? -ne 0 ]; then
    echo "ERROR: nginx configuration test failed"
    exit 1
fi

echo "Starting API server..."
GIN_MODE=release /app/server &
API_PID=$!
echo "API server started with PID $API_PID"

# Wait for API to be ready
echo "Waiting for API server to be ready..."
for i in $(seq 1 15); do
    if wget -q -O /dev/null http://127.0.0.1:8080/health 2>/dev/null; then
        echo "API server is ready (attempt $i)"
        break
    fi
    echo "API not ready yet (attempt $i/15), waiting..."
    sleep 1
done

echo "Starting Nginx..."
nginx -g "daemon off;" &
NGINX_PID=$!
echo "Nginx started with PID $NGINX_PID"

cleanup() {
    echo "Shutting down..."
    kill $API_PID $NGINX_PID 2>/dev/null
    wait $API_PID 2>/dev/null
    wait $NGINX_PID 2>/dev/null
    echo "Shutdown complete"
    exit 0
}
trap cleanup TERM INT

# Monitor both processes
while true; do
    if ! kill -0 $API_PID 2>/dev/null; then
        echo "ERROR: API server (PID $API_PID) has exited"
        kill $NGINX_PID 2>/dev/null
        exit 1
    fi
    if ! kill -0 $NGINX_PID 2>/dev/null; then
        echo "ERROR: Nginx (PID $NGINX_PID) has exited"
        kill $API_PID 2>/dev/null
        exit 1
    fi
    sleep 5
done
