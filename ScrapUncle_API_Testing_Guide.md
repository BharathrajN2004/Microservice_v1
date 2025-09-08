# ScrapUncle API Testing Guide

This guide provides comprehensive instructions for testing the ScrapUncle microservices API using the provided Postman collection.

## 📋 Overview

The ScrapUncle backend consists of three microservices:
- **Auth Service** (Port 8080): User authentication, registration, and friend management
- **Chat Service** (Port 8081): Real-time messaging between users and groups
- **Group Service** (Port 8082): Group management with role-based access control

## 🚀 Getting Started

### Prerequisites
1. Docker and Docker Compose installed
2. Postman application installed
3. All services running via `docker-compose up --build`

### Import the Collection
1. Open Postman
2. Click "Import" button
3. Select the `ScrapUncle_API_Collection.postman_collection.json` file
4. The collection will be imported with all endpoints and environment variables

## 🔧 Environment Variables

The collection includes pre-configured variables:

| Variable | Default Value | Description |
|----------|---------------|-------------|
| `AUTH_BASE_URL` | `http://localhost:8080` | Auth service base URL |
| `CHAT_BASE_URL` | `http://localhost:8081` | Chat service base URL |
| `GROUP_BASE_URL` | `http://localhost:8082` | Group service base URL |
| `AUTH_TOKEN` | (empty) | JWT token for authentication |
| `USER_ID` | (empty) | Current user's ID |
| `FRIEND_USER_ID` | (empty) | Friend's user ID |
| `GROUP_ID` | (empty) | Group ID for group operations |
| `MESSAGE_ID` | (empty) | Message ID for message operations |
| `INVITATION_ID` | (empty) | Invitation ID for group invitations |

## 📝 Testing Workflow

### 1. Health Checks
Start by verifying all services are running:
- Execute requests in the "🏥 Health Checks" folder
- All should return `200 OK` with service status

### 2. User Registration and Authentication

#### Register Users
1. **Register First User**:
   ```json
   {
     "name": "Alice Johnson",
     "email": "alice@example.com",
     "password": "SecurePassword123!"
   }
   ```

2. **Register Second User**:
   ```json
   {
     "name": "Bob Smith",
     "email": "bob@example.com",
     "password": "SecurePassword456!"
   }
   ```

#### Login and Get Token
1. **Login with First User**:
   - Use Alice's credentials
   - Copy the `token` from response
   - Set `AUTH_TOKEN` variable with the token
   - Set `USER_ID` variable with the returned user ID

2. **Login with Second User** (in a separate environment or save the token):
   - Use Bob's credentials
   - Save the token and user ID for later use

### 3. Profile Management
- **Get Profile**: Retrieve current user's profile information
- **Update Profile**: Modify user's name or other details
- **Change Password**: Update user's password

### 4. Friend Management

#### Add Friends
1. **Send Friend Request**:
   ```json
   {
     "email": "bob@example.com"
   }
   ```

2. **Accept Friend Request** (login as Bob):
   - Switch to Bob's token
   - Accept the friend request from Alice

3. **Get Friends List**: Verify friendship is established

### 5. Group Management

#### Create and Manage Groups
1. **Create Group**:
   ```json
   {
     "name": "Test Group",
     "description": "A group for testing purposes"
   }
   ```
   - Save the returned `group_id` to `GROUP_ID` variable

2. **Add Members**:
   ```json
   {
     "user_id": "{{FRIEND_USER_ID}}",
     "role": "member"
   }
   ```

3. **Get Group Details**: Verify group creation and membership

4. **Update Member Roles**: Change member permissions

### 6. Messaging

#### Direct Messages
1. **Send Direct Message**:
   ```json
   {
     "receiver_id": "{{FRIEND_USER_ID}}",
     "content": "Hello! This is a test message.",
     "message_type": "text"
   }
   ```

2. **Get Direct Messages**: Retrieve conversation history

3. **Mark as Read**: Mark messages as read

#### Group Messages
1. **Send Group Message**:
   ```json
   {
     "group_id": "{{GROUP_ID}}",
     "content": "Hello everyone in the group!",
     "message_type": "text"
   }
   ```

2. **Get Group Messages**: Retrieve group conversation

3. **Get Unread Count**: Check unread message count

## 🔍 Advanced Testing Scenarios

### End-to-End User Journey
The collection includes a complete user journey in the "🔄 End-to-End Test Scenarios" folder:

1. Register two users
2. Both users login
3. Send friend requests
4. Accept friend requests
5. Create a group
6. Add friend to group
7. Send direct messages
8. Send group messages
9. Test role-based permissions

### WebSocket Testing (NATS Real-time Messaging)
For testing real-time messaging via NATS:

#### Basic WebSocket Connection
1. Use Postman's WebSocket feature or any WebSocket client
2. Connect to: `ws://localhost:8081/ws?user_id={{USER_ID}}`
3. Once connected, you'll receive real-time message events published through NATS

#### Testing Message Events
1. **Connect WebSocket**: Use the "🔌 WebSocket Real-time Messaging" request
2. **Send a Message**: Use "Send Direct Message" or "Send Group Message" API
3. **Observe Real-time Event**: The WebSocket will receive the message event immediately via NATS

#### Testing Group Subscriptions
1. **Connect to Group WebSocket**: Use "🔌 WebSocket Group Subscription" request
2. **Subscribe to Group Events**: Send this JSON message through WebSocket:
   ```json
   {
     "type": "subscribe_group",
     "group_id": "{{GROUP_ID}}"
   }
   ```
3. **Test Group Events**: Create groups, add members, or send group messages
4. **Observe Events**: WebSocket receives group events (group_created, member_added, etc.) via NATS

#### WebSocket Message Types
- **Ping/Pong**: Send `{"type": "ping"}` to test connectivity
- **Message Events**: Automatic delivery of new messages
- **Group Events**: Real-time group activity notifications

#### Expected WebSocket Responses
```json
// Message Event (via NATS)
{
  "id": "message-uuid",
  "type": "direct",
  "sender_id": "user-uuid",
  "recipient_id": "user-uuid",
  "content": "Hello!",
  "timestamp": "2024-01-15T10:30:00Z"
}

// Group Event (via NATS)
{
  "id": "event-uuid",
  "type": "group_created",
  "group_id": "group-uuid",
  "user_id": "user-uuid",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## 🧪 Test Scripts

The collection includes automated test scripts:

### Global Tests
- Response time validation (< 5000ms)
- JSON response validation
- Status code checks

### Endpoint-Specific Tests
- Token extraction and storage
- User ID extraction
- Group ID extraction
- Error handling validation

## 🚨 Common Issues and Troubleshooting

### Authentication Issues
- **401 Unauthorized**: Check if `AUTH_TOKEN` is set correctly
- **Token Expired**: Re-login to get a fresh token

### Service Connectivity
- **Connection Refused**: Ensure all services are running via Docker Compose
- **404 Not Found**: Verify the endpoint URLs match the service routes

### Data Issues
- **400 Bad Request**: Check request body format and required fields
- **403 Forbidden**: Verify user has necessary permissions for the operation
- **404 Not Found**: Ensure referenced IDs (user, group, message) exist

### Docker Issues
- **Services Not Starting**: Check Docker logs with `docker-compose logs`
- **Port Conflicts**: Ensure ports 8080, 8081, 8082 are available

### WebSocket/NATS Issues
- **WebSocket Connection Failed**: Ensure Chat service is running on port 8081
- **No Real-time Messages**: Check if NATS service is running (`docker ps | grep nats`)
- **WebSocket Disconnects**: Verify `user_id` parameter is valid UUID
- **Missing Group Events**: Ensure user is a member of the group before subscribing
- **NATS Not Receiving Events**: Check NATS logs with `docker logs scrapuncle_nats`
- **WebSocket Authentication**: Use `user_id` parameter instead of token for WebSocket connections

## 📊 Expected Response Formats

### Authentication Response
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "uuid",
      "name": "User Name",
      "email": "user@example.com"
    },
    "token": "jwt-token-here"
  }
}
```

### Message Response
```json
{
  "success": true,
  "data": {
    "id": "message-uuid",
    "content": "Message content",
    "sender_id": "sender-uuid",
    "receiver_id": "receiver-uuid",
    "message_type": "text",
    "created_at": "2024-01-20T10:30:00Z"
  }
}
```

### Group Response
```json
{
  "success": true,
  "data": {
    "id": "group-uuid",
    "name": "Group Name",
    "description": "Group description",
    "owner_id": "owner-uuid",
    "created_at": "2024-01-20T10:30:00Z",
    "members_count": 5
  }
}
```

## 🔐 Security Testing

### Authentication Testing
- Test with invalid tokens
- Test with expired tokens
- Test without authentication headers

### Authorization Testing
- Test role-based access in groups
- Test friend-only operations
- Test owner-only operations

### Input Validation Testing
- Test with malformed JSON
- Test with missing required fields
- Test with invalid data types
- Test with SQL injection attempts
- Test with XSS payloads

## 📈 Performance Testing

### Load Testing Recommendations
1. Use Postman's Collection Runner for bulk operations
2. Test concurrent user registrations
3. Test high-frequency messaging
4. Monitor response times under load

### Metrics to Monitor
- Response times for each endpoint
- Success/failure rates
- Database connection pool usage
- Memory and CPU usage of services

## 🎯 Best Practices

1. **Always start with health checks** before running other tests
2. **Use environment variables** for dynamic data like IDs and tokens
3. **Run tests in sequence** for dependent operations (register → login → create group)
4. **Clean up test data** periodically to avoid conflicts
5. **Monitor service logs** during testing for debugging
6. **Test error scenarios** as well as happy paths
7. **Use descriptive test names** for better organization

## 📞 Support

If you encounter issues:
1. Check the service logs: `docker-compose logs [service-name]`
2. Verify all services are healthy
3. Ensure proper environment variable configuration
4. Review the API documentation in the codebase

Happy Testing! 🚀