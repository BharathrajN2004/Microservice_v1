#!/bin/bash

# ScrapUncle Services Startup Script
# This script starts database services with Docker and microservices with Go

echo -e "\033[32mStarting ScrapUncle Microservices...\033[0m"

# Check if Docker is running
echo -e "\033[33mChecking Docker status...\033[0m"
if ! docker version > /dev/null 2>&1; then
    echo -e "\033[31mError: Docker is not running. Please start Docker first.\033[0m"
    echo -e "\033[33mAfter starting Docker, run this script again.\033[0m"
    exit 1
fi

echo -e "\033[32mDocker is running!\033[0m"

# Start database services with Docker Compose
echo -e "\033[33mStarting database services (PostgreSQL, NATS, Redis)...\033[0m"
if ! docker-compose up -d postgres nats redis; then
    echo -e "\033[31mError: Failed to start database services\033[0m"
    echo -e "\033[33mCheck Docker Compose logs with: docker-compose logs\033[0m"
    exit 1
fi

echo -e "\033[32mDatabase services started successfully!\033[0m"
sleep 3  # Wait for services to be ready

# Check if Go is installed
echo -e "\033[33mChecking Go installation...\033[0m"
if ! go version > /dev/null 2>&1; then
    echo -e "\033[31mError: Go is not installed or not in PATH.\033[0m"
    echo -e "\033[33mPlease install Go from https://golang.org/dl/\033[0m"
    exit 1
fi

echo -e "\033[32mGo is installed!\033[0m"

# Function to start a service in background
start_service() {
    local service_name="$1"
    local service_path="$2"
    local http_port="$3"
    local grpc_port="$4"
    
    echo -e "\033[36mStarting $service_name...\033[0m"
    
    # Start service in background and capture PID
    (cd "$(pwd)" && go run "./services/$service_path") &
    local pid=$!
    
    # Wait a moment for the service to start
    sleep 2
    
    # Check if process is still running
    if kill -0 "$pid" 2>/dev/null; then
        echo -e "\033[32m$service_name started successfully on HTTP:$http_port, gRPC:$grpc_port (PID: $pid)\033[0m"
        echo "$pid"
    else
        echo -e "\033[31mFailed to start $service_name\033[0m"
        return 1
    fi
}

echo -e "\033[33mStarting services...\033[0m"
echo ""

# Array to store PIDs
pids=()

# Start Auth Service
auth_pid=$(start_service "Auth Service" "auth" 8090 9080)
if [ $? -ne 0 ]; then
    echo -e "\033[31mFailed to start Auth Service. Exiting...\033[0m"
    exit 1
fi
pids+=("$auth_pid")

# Start Chat Service
chat_pid=$(start_service "Chat Service" "chat" 8081 9081)
if [ $? -ne 0 ]; then
    echo -e "\033[31mFailed to start Chat Service. Stopping Auth Service...\033[0m"
    kill "$auth_pid" 2>/dev/null
    exit 1
fi
pids+=("$chat_pid")

# Start Group Service
group_pid=$(start_service "Group Service" "group" 8092 9082)
if [ $? -ne 0 ]; then
    echo -e "\033[31mFailed to start Group Service. Stopping other services...\033[0m"
    kill "$auth_pid" "$chat_pid" 2>/dev/null
    exit 1
fi
pids+=("$group_pid")

echo ""
echo -e "\033[32mAll services started successfully!\033[0m"
echo ""
echo -e "\033[36mServices are running on:\033[0m"
echo -e "\033[37m  - Auth Service: http://localhost:8090 (gRPC: 9080)\033[0m"
echo -e "\033[37m  - Chat Service: http://localhost:8081 (gRPC: 9081)\033[0m"
echo -e "\033[37m  - Group Service: http://localhost:8092 (gRPC: 9082)\033[0m"
echo ""
echo -e "\033[33mNote: Make sure your database is running separately.\033[0m"
echo -e "\033[33mServices are running in background processes.\033[0m"
echo ""
echo -e "\033[36mUseful commands:\033[0m"
echo -e "\033[33m  - Check processes: ps aux | grep 'go run'\033[0m"
echo -e "\033[33m  - Stop all services: kill ${pids[*]}\033[0m"
echo ""
echo -e "\033[33mPress Ctrl+C to stop all services and exit.\033[0m"

# Function to cleanup on exit
cleanup() {
    echo -e "\033[33mStopping services...\033[0m"
    kill "${pids[@]}" 2>/dev/null
    echo -e "\033[32mAll services stopped.\033[0m"
    exit 0
}

# Set trap for cleanup
trap cleanup SIGINT SIGTERM

# Keep the script running and monitor services
while true; do
    sleep 5
    
    # Check if any service has failed
    failed_services=()
    
    if ! kill -0 "$auth_pid" 2>/dev/null; then
        failed_services+=("Auth")
    fi
    
    if ! kill -0 "$chat_pid" 2>/dev/null; then
        failed_services+=("Chat")
    fi
    
    if ! kill -0 "$group_pid" 2>/dev/null; then
        failed_services+=("Group")
    fi
    
    if [ ${#failed_services[@]} -gt 0 ]; then
        echo -e "\033[31mService(s) failed: ${failed_services[*]}\033[0m"
        cleanup
    fi
done