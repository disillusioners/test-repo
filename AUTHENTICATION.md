# Authentication System

## Overview
This service uses token-based authentication with session management.

## Known Issues

### ⚠️ Race Condition in Token Validation

**Problem:** Users report being randomly logged out even with valid tokens.

**Root Cause:** The `AuthMiddleware`'s `ValidateSession` method has a race condition:

1. The cleanup goroutine (`cleanupExpiredSessions`) acquires a write lock to delete expired tokens
2. The `ValidateSession` acquires a read lock to check tokens
3. **Race Condition:** When multiple concurrent requests validate the same token:
   - Request A: Acquires read lock, checks token (valid)
   - Cleanup: Acquires write lock, deletes token
   - Request A: Releases read lock, proceeds
   - Request B: Acquires read lock, checks token (MISSING - was just deleted)
   - Request B: Returns "session not found" - User logged out!

**Solution:** Use atomic operations or add retry logic in `ValidateSession`.

## Implementation

### Session Creation
```go
session, err := sessionManager.CreateSession(userID)
```

### Token Validation
```go
session, err := sessionManager.ValidateSession(token)
if err != nil {
    // Token invalid or expired
    return err
}
```

### Middleware
The `AuthMiddleware` automatically validates tokens from the `Authorization` header:
```
Authorization: Bearer <token>
```

## Session Lifecycle
- **Created:** When user logs in
- **Duration:** 24 hours
- **Cleanup:** Every 5 minutes
- **Invalidated:** On logout
