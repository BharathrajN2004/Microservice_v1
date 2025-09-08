# NATS WebSocket Real-time Messaging Fix Guide

## Issues Identified and Fixed

### 1. **Port Configuration Mismatch** ✅ FIXED
**Problem**: Chat service was configured to run on port 8091 in Docker Compose, but the Hoppscotch collection and testing guide expected it on port 8081.

**Files Updated**:
- `docker-compose.yml`: Changed HTTP_CHAT_PORT from 8091 to 8081
- `start-services.ps1`: Updated port display
- `start-services.sh`: Updated port references
- `.env`: Changed HTTP_CHAT_PORT to 8081

### 2. **WebSocket Handler Issues** ✅ FIXED
**Problems**:
- No message filtering for connected users
- Blocking select statement preventing proper WebSocket handling
- Missing user-specific message filtering
- Poor goroutine management

**Fixes Applied**:
- Added proper message filtering based on sender/recipient ID
- Implemented non-blocking WebSocket message handling
- Separated WebSocket read/write operations into different goroutines
- Added proper context cancellation and cleanup
- Improved error handling and logging

### 3. **NATS Consumer Configuration** ✅ FIXED
**Problem**: Using shared durable consumers meant only one WebSocket connection could receive messages.

**Fix**: Changed to ephemeral consumers with `DeliverAll()` and `AckExplicit()` options for real-time delivery to multiple WebSocket connections.

## Testing the Fixes

### Step 1: Restart Services
```powershell
# Stop existing services
docker-compose down

# Start services with updated configuration
docker-compose up -d --build

# Check service status
docker-compose ps
```

### Step 2: Verify NATS Connection
```powershell
# Check NATS logs
docker logs scrapuncle_nats

# Check chat service logs
docker logs scrapuncle_chat
```

### Step 3: Test WebSocket Connection

#### Using Postman:
1. **Connect to WebSocket**:
   - URL: `ws://localhost:8081/ws?user_id={{USER_ID}}`
   - Replace `{{USER_ID}}` with a valid UUID

2. **Send a Ping**:
   ```json
   {
     "type": "ping"
   }
   ```
   - Expected response: `{"type": "pong"}`

3. **Subscribe to Group Events**:
   ```json
   {
     "type": "subscribe_group",
     "group_id": "your-group-uuid"
   }
   ```
   - Expected response: `{"type": "subscription_confirmed", "group_id": "your-group-uuid"}`

### Step 4: Test Real-time Messaging

1. **Keep WebSocket Connected**: Maintain the WebSocket connection from Step 3

2. **Send a Direct Message** (using REST API):
   ```bash
   curl -X POST http://localhost:8081/api/v1/chat/send \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{
       "recipient_id": "recipient-uuid",
       "content": "Hello from NATS!"
     }'
   ```

3. **Expected WebSocket Response**:
   ```json
   {
     "id": "message-uuid",
     "type": "direct",
     "sender_id": "sender-uuid",
     "recipient_id": "recipient-uuid",
     "content": "Hello from NATS!",
     "timestamp": "2024-01-20T10:30:00Z"
   }
   ```

### Step 5: Test Group Messaging

1. **Send a Group Message** (using REST API):
   ```bash
   curl -X POST http://localhost:8081/api/v1/chat/send \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{
       "group_id": "group-uuid",
       "content": "Hello group from NATS!"
     }'
   ```

2. **Expected WebSocket Response**:
   ```json
   {
     "id": "message-uuid",
     "type": "group",
     "sender_id": "sender-uuid",
     "group_id": "group-uuid",
     "content": "Hello group from NATS!",
     "timestamp": "2024-01-20T10:30:00Z"
   }
   ```

## Debugging Tips

### Check Service Logs
```powershell
# Real-time logs for all services
docker-compose logs -f

# Specific service logs
docker-compose logs -f chat-service
docker-compose logs -f nats
```

### Verify NATS Streams
```bash
# Connect to NATS container
docker exec -it scrapuncle_nats sh

# Check JetStream info (if nats CLI is available)
nats stream ls
nats stream info MESSAGES
nats stream info GROUPS
```

### Common Issues and Solutions

1. **WebSocket Connection Refused**:
   - Ensure chat service is running on port 8081
   - Check firewall settings
   - Verify Docker port mapping

2. **No Real-time Messages**:
   - Check NATS service status: `docker ps | grep nats`
   - Verify message publishing in chat service logs
   - Ensure WebSocket is connected with valid user_id

3. **Messages Not Filtered Correctly**:
   - Verify user_id in WebSocket URL is correct
   - Check message filtering logic in logs
   - Ensure sender/recipient IDs match connected user

4. **Multiple Connections Not Working**:
   - Confirmed: Now using ephemeral consumers
   - Each WebSocket connection gets its own consumer
   - Messages are delivered to all connected clients

## Performance Monitoring

### NATS Monitoring
- NATS monitoring interface: http://localhost:8222
- Check JetStream statistics and consumer info

### Application Logs
- Enable debug logging to see detailed NATS message flow
- Monitor WebSocket connection counts
- Track message delivery rates

## Next Steps

1. **Test with Multiple Users**: Connect multiple WebSocket clients simultaneously
2. **Load Testing**: Test with high message volumes
3. **Error Scenarios**: Test connection drops, service restarts
4. **Group Membership**: Verify group event filtering works correctly

## Summary

The NATS WebSocket real-time messaging should now work correctly with:
- ✅ Proper port configuration (8081)
- ✅ User-specific message filtering
- ✅ Multiple WebSocket connection support
- ✅ Improved error handling and logging
- ✅ Proper goroutine management
- ✅ Ephemeral NATS consumers for real-time delivery

All WebSocket connections should now receive real-time messages when:
- Direct messages are sent to/from the connected user
- Group messages are sent to groups the user belongs to
- Group events occur for subscribed groups