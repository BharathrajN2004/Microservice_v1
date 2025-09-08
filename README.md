# ScrapUncle - Microservices Chat Application

A scalable microservices-based chat application built with Go, featuring real-time messaging, group management, and user authentication.

## Architecture

The application consists of three main microservices:

- **Auth Service** (Port 8080): User authentication, registration, and friend management
- **Chat Service** (Port 8081): Real-time messaging between users and groups
- **Group Service** (Port 8082): Group creation, management, and member administration

## Technology Stack

- **Backend**: Go 1.21+
- **Web Framework**: Fiber v2
- **Database**: PostgreSQL with Ent ORM
- **Message Broker**: NATS JetStream
- **Cache**: Redis
- **Dependency Injection**: Fx
- **Containerization**: Docker & Docker Compose
- **Real-time Communication**: WebSockets

## Prerequisites

- Go 1.21 or higher
- Docker Desktop
- Git

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd scapuncle
```

### 2. Start Docker Desktop

Make sure Docker Desktop is running on your system.

### 3. Start Services

**Option A: Using PowerShell Script (Recommended)**
```powershell
.\start-services.ps1
```

**Option B: Manual Docker Commands**
```bash
# Build images
docker build -t scapuncle-auth-service -f services/auth/Dockerfile .
docker build -t scapuncle-chat-service -f services/chat/Dockerfile .
docker build -t scapuncle-group-service -f services/group/Dockerfile .

# Start all services
docker-compose up -d
```

### 4. Initialize Database

The database will be automatically initialized with the schema and sample data when PostgreSQL starts.

## Service Endpoints

### Auth Service (http://localhost:8080)

- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/auth/profile` - Get user profile
- `PUT /api/auth/profile` - Update user profile
- `PUT /api/auth/password` - Change password
- `GET /api/auth/friends` - Get friends list
- `POST /api/auth/friends/request` - Send friend request
- `PUT /api/auth/friends/accept` - Accept friend request
- `DELETE /api/auth/friends/remove` - Remove friend

### Chat Service (http://localhost:8081)

- `POST /api/chat/send` - Send message
- `GET /api/chat/direct/:userId` - Get direct messages
- `GET /api/chat/group/:groupId` - Get group messages
- `PUT /api/chat/read/:messageId` - Mark message as read
- `DELETE /api/chat/:messageId` - Delete message
- `GET /api/chat/unread` - Get unread message count
- `GET /api/chat/ws` - WebSocket endpoint for real-time messaging

### Group Service (http://localhost:8082)

- `POST /api/groups` - Create group
- `GET /api/groups/:id` - Get group details
- `GET /api/groups/user/:userId` - Get user's groups
- `PUT /api/groups/:id` - Update group
- `DELETE /api/groups/:id` - Delete group
- `POST /api/groups/:id/members` - Add member
- `GET /api/groups/:id/members` - Get group members
- `PUT /api/groups/:id/members/:userId/role` - Update member role
- `DELETE /api/groups/:id/members/:userId` - Remove member
- `POST /api/groups/:id/invite` - Send group invitation
- `PUT /api/groups/invitations/:id/accept` - Accept invitation
- `PUT /api/groups/invitations/:id/decline` - Decline invitation
- `GET /api/groups/invitations/user/:userId` - Get user invitations