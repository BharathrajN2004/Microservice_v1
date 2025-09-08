# gRPC Code Generation Script
# This script generates Go code from Protocol Buffer definitions

Write-Host "Generating gRPC code from proto files..." -ForegroundColor Green

# Check if protoc is installed
try {
    protoc --version | Out-Null
    Write-Host "Protocol Compiler (protoc) found!" -ForegroundColor Green
} catch {
    Write-Host "Error: Protocol Compiler (protoc) not found." -ForegroundColor Red
    Write-Host "Please install protoc from: https://grpc.io/docs/protoc-installation/" -ForegroundColor Yellow
    Write-Host "Or using chocolatey: choco install protoc" -ForegroundColor Yellow
    exit 1
}

# Check if protoc-gen-go is installed
try {
    protoc-gen-go --version | Out-Null
    Write-Host "protoc-gen-go found!" -ForegroundColor Green
} catch {
    Write-Host "Installing protoc-gen-go..." -ForegroundColor Yellow
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Failed to install protoc-gen-go" -ForegroundColor Red
        exit 1
    }
}

# Check if protoc-gen-go-grpc is installed
try {
    protoc-gen-go-grpc --version | Out-Null
    Write-Host "protoc-gen-go-grpc found!" -ForegroundColor Green
} catch {
    Write-Host "Installing protoc-gen-go-grpc..." -ForegroundColor Yellow
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Failed to install protoc-gen-go-grpc" -ForegroundColor Red
        exit 1
    }
}

# Create output directories
$outputDirs = @(
    "generated/auth",
    "generated/chat",
    "generated/group"
)

foreach ($dir in $outputDirs) {
    if (!(Test-Path $dir)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
        Write-Host "Created directory: $dir" -ForegroundColor Cyan
    }
}

# Generate Auth service
Write-Host "Generating Auth service..." -ForegroundColor Cyan
protoc --go_out=generated/auth --go_opt=paths=source_relative `
       --go-grpc_out=generated/auth --go-grpc_opt=paths=source_relative `
       proto/auth/auth.proto

if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to generate Auth service" -ForegroundColor Red
    exit 1
}

# Generate Chat service
Write-Host "Generating Chat service..." -ForegroundColor Cyan
protoc --go_out=generated/chat --go_opt=paths=source_relative `
       --go-grpc_out=generated/chat --go-grpc_opt=paths=source_relative `
       proto/chat/chat.proto

if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to generate Chat service" -ForegroundColor Red
    exit 1
}

# Generate Group service
Write-Host "Generating Group service..." -ForegroundColor Cyan
protoc --go_out=generated/group --go_opt=paths=source_relative `
       --go-grpc_out=generated/group --go-grpc_opt=paths=source_relative `
       proto/group/group.proto

if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to generate Group service" -ForegroundColor Red
    exit 1
}

Write-Host "gRPC code generation completed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Generated files:" -ForegroundColor Cyan
Write-Host "  - generated/auth/auth.pb.go" -ForegroundColor White
Write-Host "  - generated/auth/auth_grpc.pb.go" -ForegroundColor White
Write-Host "  - generated/chat/chat.pb.go" -ForegroundColor White
Write-Host "  - generated/chat/chat_grpc.pb.go" -ForegroundColor White
Write-Host "  - generated/group/group.pb.go" -ForegroundColor White
Write-Host "  - generated/group/group_grpc.pb.go" -ForegroundColor White