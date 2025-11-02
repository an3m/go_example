# Task Management System API Documentation

## Overview

The Task Management System API is a RESTful web service built with Go and Gin framework. It provides endpoints for user authentication, task management, and user profile management.

**Base URL**: `http://localhost:8080/api/v1`  
**Content-Type**: `application/json`  
**Authentication**: JWT Bearer Token

## Table of Contents

1. [Authentication](#authentication)
2. [User Management](#user-management)
3. [Task Management](#task-management)
4. [Error Handling](#error-handling)
5. [Data Models](#data-models)
6. [Status Codes](#status-codes)

---

## Authentication

### Register User

Creates a new user account.

**Endpoint**: `POST /auth/register`  
**Authentication**: Not required

#### Request Body

```json
{
  "email": "user@example.com",
  "username": "username",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe"
}
```

#### Request Validation

- `email`: Required, valid email format
- `username`: Required, 3-20 characters
- `password`: Required, minimum 6 characters
- `first_name`: Required, 1-50 characters
- `last_name`: Required, 1-50 characters

#### Response

**Success (201 Created)**
```json
{
  "message": "User registered successfully",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "is_active": true,
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (400 Bad Request)**
```json
{
  "error": "user with this email already exists"
}
```

#### Example cURL

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "username": "johndoe",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

---

### Login User

Authenticates a user and returns a JWT token.

**Endpoint**: `POST /auth/login`  
**Authentication**: Not required

#### Request Body

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

#### Response

**Success (200 OK)**
```json
{
  "message": "Login successful",
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "username": "username",
      "first_name": "John",
      "last_name": "Doe",
      "is_active": true,
      "created_at": "2025-10-10T03:10:27.395Z",
      "updated_at": "2025-10-10T03:10:27.395Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**Error (401 Unauthorized)**
```json
{
  "error": "invalid credentials"
}
```

#### Example cURL

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

---

## User Management

All user management endpoints require authentication via JWT Bearer token.

### Get User Profile

Retrieves the current user's profile information.

**Endpoint**: `GET /users/profile`  
**Authentication**: Required

#### Headers

```
Authorization: Bearer <jwt_token>
```

#### Response

**Success (200 OK)**
```json
{
  "message": "Profile retrieved successfully",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "is_active": true,
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (401 Unauthorized)**
```json
{
  "error": "User ID not found in context"
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Update User Profile

Updates the current user's profile information.

**Endpoint**: `PUT /users/profile`  
**Authentication**: Required

#### Request Body

```json
{
  "first_name": "John",
  "last_name": "Smith",
  "username": "johnsmith"
}
```

#### Request Validation

- `first_name`: Required, 1-50 characters
- `last_name`: Required, 1-50 characters
- `username`: Required, 3-20 characters, must be unique

#### Response

**Success (200 OK)**
```json
{
  "message": "Profile updated successfully",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "username": "johnsmith",
    "first_name": "John",
    "last_name": "Smith",
    "is_active": true,
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (400 Bad Request)**
```json
{
  "error": "username already taken"
}
```

#### Example cURL

```bash
curl -X PUT http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Smith",
    "username": "johnsmith"
  }'
```

---

### Change Password

Changes the current user's password.

**Endpoint**: `PUT /users/password`  
**Authentication**: Required

#### Request Body

```json
{
  "current_password": "oldpassword123",
  "new_password": "newpassword456"
}
```

#### Request Validation

- `current_password`: Required
- `new_password`: Required, minimum 6 characters

#### Response

**Success (200 OK)**
```json
{
  "message": "Password changed successfully"
}
```

**Error (400 Bad Request)**
```json
{
  "error": "current password is incorrect"
}
```

#### Example cURL

```bash
curl -X PUT http://localhost:8080/api/v1/users/password \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "current_password": "oldpassword123",
    "new_password": "newpassword456"
  }'
```

---

### Deactivate Account

Deactivates the current user's account.

**Endpoint**: `DELETE /users/account`  
**Authentication**: Required

#### Response

**Success (200 OK)**
```json
{
  "message": "Account deactivated successfully"
}
```

#### Example cURL

```bash
curl -X DELETE http://localhost:8080/api/v1/users/account \
  -H "Authorization: Bearer <jwt_token>"
```

---

## Task Management

All task management endpoints require authentication via JWT Bearer token.

### Create Task

Creates a new task for the authenticated user.

**Endpoint**: `POST /tasks`  
**Authentication**: Required

#### Request Body

```json
{
  "title": "Complete project documentation",
  "description": "Write comprehensive API documentation for the task management system",
  "priority": "high",
  "due_date": "2025-10-15T23:59:59Z"
}
```

#### Request Validation

- `title`: Required, 1-200 characters
- `description`: Optional, maximum 1000 characters
- `priority`: Required, one of: `low`, `medium`, `high`, `urgent`
- `due_date`: Optional, ISO 8601 datetime format, cannot be in the past

#### Response

**Success (201 Created)**
```json
{
  "message": "Task created successfully",
  "task": {
    "id": "uuid",
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation for the task management system",
    "status": "pending",
    "priority": "high",
    "due_date": "2025-10-15T23:59:59Z",
    "user_id": "uuid",
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (400 Bad Request)**
```json
{
  "error": "due date cannot be in the past"
}
```

#### Example cURL

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation",
    "priority": "high",
    "due_date": "2025-10-15T23:59:59Z"
  }'
```

---

### List Tasks

Retrieves tasks for the authenticated user with optional filtering and pagination.

**Endpoint**: `GET /tasks`  
**Authentication**: Required

#### Query Parameters

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `status` | string | Filter by task status | All statuses |
| `priority` | string | Filter by task priority | All priorities |
| `limit` | integer | Number of tasks per page | 10 |
| `offset` | integer | Number of tasks to skip | 0 |

#### Valid Values

- **Status**: `pending`, `in_progress`, `completed`, `cancelled`
- **Priority**: `low`, `medium`, `high`, `urgent`

#### Response

**Success (200 OK)**
```json
{
  "message": "Tasks retrieved successfully",
  "data": {
    "tasks": [
      {
        "id": "uuid",
        "title": "Complete project documentation",
        "description": "Write comprehensive API documentation",
        "status": "pending",
        "priority": "high",
        "due_date": "2025-10-15T23:59:59Z",
        "user_id": "uuid",
        "created_at": "2025-10-10T03:10:27.395Z",
        "updated_at": "2025-10-10T03:10:27.395Z"
      }
    ],
    "total": 1,
    "limit": 10,
    "offset": 0
  }
}
```

#### Example cURL

```bash
# Get all tasks
curl -X GET "http://localhost:8080/api/v1/tasks" \
  -H "Authorization: Bearer <jwt_token>"

# Get pending tasks with pagination
curl -X GET "http://localhost:8080/api/v1/tasks?status=pending&limit=5&offset=0" \
  -H "Authorization: Bearer <jwt_token>"

# Get high priority tasks
curl -X GET "http://localhost:8080/api/v1/tasks?priority=high" \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Get Task by ID

Retrieves a specific task by its ID.

**Endpoint**: `GET /tasks/{id}`  
**Authentication**: Required

#### Path Parameters

- `id`: Task UUID

#### Response

**Success (200 OK)**
```json
{
  "message": "Task retrieved successfully",
  "task": {
    "id": "uuid",
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation",
    "status": "pending",
    "priority": "high",
    "due_date": "2025-10-15T23:59:59Z",
    "user_id": "uuid",
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "username": "username",
      "first_name": "John",
      "last_name": "Doe"
    },
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (404 Not Found)**
```json
{
  "error": "task not found"
}
```

**Error (403 Forbidden)**
```json
{
  "error": "access denied"
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/api/v1/tasks/{task_id} \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Update Task

Updates an existing task.

**Endpoint**: `PUT /tasks/{id}`  
**Authentication**: Required

#### Path Parameters

- `id`: Task UUID

#### Request Body

```json
{
  "title": "Updated task title",
  "description": "Updated task description",
  "priority": "medium",
  "due_date": "2025-10-20T23:59:59Z"
}
```

#### Request Validation

- `title`: Optional, 1-200 characters
- `description`: Optional, maximum 1000 characters
- `priority`: Optional, one of: `low`, `medium`, `high`, `urgent`
- `due_date`: Optional, ISO 8601 datetime format, cannot be in the past

#### Response

**Success (200 OK)**
```json
{
  "message": "Task updated successfully",
  "task": {
    "id": "uuid",
    "title": "Updated task title",
    "description": "Updated task description",
    "status": "pending",
    "priority": "medium",
    "due_date": "2025-10-20T23:59:59Z",
    "user_id": "uuid",
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

#### Example cURL

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/{task_id} \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated task title",
    "description": "Updated task description",
    "priority": "medium"
  }'
```

---

### Update Task Status

Updates the status of a specific task.

**Endpoint**: `PATCH /tasks/{id}/status`  
**Authentication**: Required

#### Path Parameters

- `id`: Task UUID

#### Request Body

```json
{
  "status": "in_progress"
}
```

#### Request Validation

- `status`: Required, one of: `pending`, `in_progress`, `completed`, `cancelled`

#### Status Transition Rules

- `pending` → `in_progress`, `completed`, `cancelled`
- `in_progress` → `completed`, `cancelled`
- `completed` → Cannot be changed
- `cancelled` → Cannot be changed

#### Response

**Success (200 OK)**
```json
{
  "message": "Task status updated successfully",
  "task": {
    "id": "uuid",
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation",
    "status": "in_progress",
    "priority": "high",
    "due_date": "2025-10-15T23:59:59Z",
    "user_id": "uuid",
    "created_at": "2025-10-10T03:10:27.395Z",
    "updated_at": "2025-10-10T03:10:27.395Z"
  }
}
```

**Error (400 Bad Request)**
```json
{
  "error": "task cannot be marked as completed"
}
```

#### Example cURL

```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{task_id}/status \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }'
```

---

### Delete Task

Deletes a specific task.

**Endpoint**: `DELETE /tasks/{id}`  
**Authentication**: Required

#### Path Parameters

- `id`: Task UUID

#### Response

**Success (200 OK)**
```json
{
  "message": "Task deleted successfully"
}
```

**Error (404 Not Found)**
```json
{
  "error": "task not found"
}
```

**Error (403 Forbidden)**
```json
{
  "error": "access denied"
}
```

#### Example cURL

```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/{task_id} \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Get Task Statistics

Retrieves task statistics for the authenticated user.

**Endpoint**: `GET /tasks/stats`  
**Authentication**: Required

#### Response

**Success (200 OK)**
```json
{
  "message": "Task statistics retrieved successfully",
  "stats": {
    "total": 10,
    "pending": 3,
    "in_progress": 2,
    "completed": 4,
    "cancelled": 1,
    "overdue": 1
  }
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/api/v1/tasks/stats \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Get Overdue Tasks

Retrieves all overdue tasks for the authenticated user.

**Endpoint**: `GET /tasks/overdue`  
**Authentication**: Required

#### Response

**Success (200 OK)**
```json
{
  "message": "Overdue tasks retrieved successfully",
  "tasks": [
    {
      "id": "uuid",
      "title": "Overdue task",
      "description": "This task is overdue",
      "status": "pending",
      "priority": "high",
      "due_date": "2025-10-05T23:59:59Z",
      "user_id": "uuid",
      "created_at": "2025-10-10T03:10:27.395Z",
      "updated_at": "2025-10-10T03:10:27.395Z"
    }
  ]
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/api/v1/tasks/overdue \
  -H "Authorization: Bearer <jwt_token>"
```

---

### Get Tasks Due Soon

Retrieves tasks due within the next 24 hours for the authenticated user.

**Endpoint**: `GET /tasks/due-soon`  
**Authentication**: Required

#### Response

**Success (200 OK)**
```json
{
  "message": "Tasks due soon retrieved successfully",
  "tasks": [
    {
      "id": "uuid",
      "title": "Task due soon",
      "description": "This task is due within 24 hours",
      "status": "pending",
      "priority": "medium",
      "due_date": "2025-10-11T10:00:00Z",
      "user_id": "uuid",
      "created_at": "2025-10-10T03:10:27.395Z",
      "updated_at": "2025-10-10T03:10:27.395Z"
    }
  ]
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/api/v1/tasks/due-soon \
  -H "Authorization: Bearer <jwt_token>"
```

---

## Error Handling

The API uses standard HTTP status codes and returns error messages in JSON format.

### Common Error Responses

#### 400 Bad Request
```json
{
  "error": "Validation error message"
}
```

#### 401 Unauthorized
```json
{
  "error": "Authorization header required"
}
```

#### 403 Forbidden
```json
{
  "error": "Access denied"
}
```

#### 404 Not Found
```json
{
  "error": "Resource not found"
}
```

#### 500 Internal Server Error
```json
{
  "error": "Internal server error"
}
```

### Validation Errors

The API validates request data and returns specific error messages:

- **Email validation**: "Invalid email format"
- **Password validation**: "Password must be at least 6 characters long"
- **Username validation**: "Username must be between 3 and 20 characters"
- **Date validation**: "Due date cannot be in the past"
- **Status validation**: "Invalid status value"
- **Priority validation**: "Invalid priority value"

---

## Data Models

### User Model

```json
{
  "id": "uuid",
  "email": "string",
  "username": "string",
  "first_name": "string",
  "last_name": "string",
  "is_active": "boolean",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Task Model

```json
{
  "id": "uuid",
  "title": "string",
  "description": "string",
  "status": "pending|in_progress|completed|cancelled",
  "priority": "low|medium|high|urgent",
  "due_date": "datetime|null",
  "user_id": "uuid",
  "user": "User object (when included)",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Task Statistics Model

```json
{
  "total": "integer",
  "pending": "integer",
  "in_progress": "integer",
  "completed": "integer",
  "cancelled": "integer",
  "overdue": "integer"
}
```

---

## Status Codes

| Code | Description |
|------|-------------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 204 | No Content - Request successful, no content returned |
| 400 | Bad Request - Invalid request data |
| 401 | Unauthorized - Authentication required |
| 403 | Forbidden - Access denied |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error - Server error |

---

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <jwt_token>
```

### Token Format

JWT tokens contain the following claims:
- `user_id`: User's unique identifier
- `email`: User's email address
- `exp`: Token expiration time
- `iat`: Token issued at time

### Token Expiration

Tokens expire after 24 hours by default. When a token expires, the client should redirect the user to the login page.

---

## Rate Limiting

The API implements rate limiting to prevent abuse:

- **General API**: 10 requests per second per IP
- **Login endpoint**: 5 requests per minute per IP

Rate limit headers are included in responses:
- `X-RateLimit-Limit`: Request limit per time window
- `X-RateLimit-Remaining`: Remaining requests in current window
- `X-RateLimit-Reset`: Time when the rate limit resets

---

## CORS

The API supports Cross-Origin Resource Sharing (CORS) for the following origins:
- `http://localhost:3000` (React development server)
- `http://localhost:5173` (Vite development server)

---

## Health Check

### Check API Status

**Endpoint**: `GET /health`  
**Authentication**: Not required

#### Response

**Success (200 OK)**
```json
{
  "status": "ok",
  "message": "Task Management System API is running"
}
```

#### Example cURL

```bash
curl -X GET http://localhost:8080/health
```

---

## Examples

### Complete Workflow Example

1. **Register a new user**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "username": "johndoe",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

2. **Login to get JWT token**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

3. **Create a task**
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go programming",
    "description": "Complete Go tutorial and build a project",
    "priority": "high",
    "due_date": "2025-10-20T23:59:59Z"
  }'
```

4. **Get all tasks**
```bash
curl -X GET http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>"
```

5. **Update task status**
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{task_id}/status \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }'
```

---

## Support

For API support or questions, please refer to the project documentation or create an issue in the repository.

**API Version**: 1.0  
**Last Updated**: October 10, 2025




