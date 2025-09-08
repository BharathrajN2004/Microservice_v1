# ScrapUncle Services Startup Script
# This script starts database services with Docker and microservices with Go

Write-Host "Starting ScrapUncle Microservices..." -ForegroundColor Green

# Check if Docker is running
Write-Host "Checking Docker status..." -ForegroundColor Yellow
try {
    docker version | Out-Null
    Write-Host "Docker is running!" -ForegroundColor Green
} catch {
    Write-Host "Error: Docker is not running. Please start Docker first." -ForegroundColor Red
    Write-Host "After starting Docker, run this script again." -ForegroundColor Yellow
    exit 1
}

# Start all services with Docker Compose
Write-Host "Starting all services with Docker Compose..." -ForegroundColor Yellow
try {
    docker-compose up -d --build
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to start services"
    }
    Write-Host "All services started successfully with Docker!" -ForegroundColor Green
    Start-Sleep -Seconds 5  # Wait for services to be ready
} catch {
    Write-Host "Error: Failed to start services with Docker Compose" -ForegroundColor Red
    Write-Host "Check Docker Compose logs with: docker-compose logs" -ForegroundColor Yellow
    exit 1
}

Write-Host ""
Write-Host "All services are now running in Docker containers!" -ForegroundColor Green
Write-Host ""
Write-Host "Services are available on:" -ForegroundColor Cyan
Write-Host "  - Auth Service: http://localhost:8090 (gRPC: 9080)" -ForegroundColor White
Write-Host "  - Chat Service: http://localhost:8081 (gRPC: 9081)" -ForegroundColor White
Write-Host "  - Group Service: http://localhost:8092 (gRPC: 9082)" -ForegroundColor White
Write-Host "  - PostgreSQL: localhost:5433" -ForegroundColor White
Write-Host "  - NATS: localhost:4222" -ForegroundColor White
Write-Host "  - Redis: localhost:6379" -ForegroundColor White
Write-Host ""
Write-Host "Useful Docker Compose commands:" -ForegroundColor Cyan
Write-Host "  - Check container status: docker-compose ps" -ForegroundColor Yellow
Write-Host "  - View service logs: docker-compose logs [service-name]" -ForegroundColor Yellow
Write-Host "  - Stop all services: docker-compose down" -ForegroundColor Yellow
Write-Host "  - Restart a service: docker-compose restart [service-name]" -ForegroundColor Yellow
Write-Host "  - View real-time logs: docker-compose logs -f [service-name]" -ForegroundColor Yellow
Write-Host ""
Write-Host "All services are running in detached mode." -ForegroundColor Green
Write-Host "Use 'docker-compose down' to stop all services." -ForegroundColor Yellow