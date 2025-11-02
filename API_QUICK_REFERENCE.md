# Task Management System API - Quick Reference

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All protected endpoints require JWT token in Authorization header:
```
Authorization: Bearer <jwt_token>
```

---

## 🔐 Authentication Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/auth/register` | Register new user | ❌ |
| POST | `/auth/login` | Login user | ❌ |

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "username",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

### Login User
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

---

## 👤 User Management Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/users/profile` | Get user profile | ✅ |
| PUT | `/users/profile` | Update user profile | ✅ |
| PUT | `/users/password` | Change password | ✅ |
| DELETE | `/users/account` | Deactivate account | ✅ |

### Get Profile
```bash
curl -X GET http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <jwt_token>"
```

### Update Profile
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

### Change Password
```bash
curl -X PUT http://localhost:8080/api/v1/users/password \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "current_password": "oldpassword",
    "new_password": "newpassword"
  }'
```

---

## 📋 Task Management Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/tasks` | List tasks | ✅ |
| POST | `/tasks` | Create task | ✅ |
| GET | `/tasks/{id}` | Get task by ID | ✅ |
| PUT | `/tasks/{id}` | Update task | ✅ |
| PATCH | `/tasks/{id}/status` | Update task status | ✅ |
| DELETE | `/tasks/{id}` | Delete task | ✅ |
| GET | `/tasks/stats` | Get task statistics | ✅ |
| GET | `/tasks/overdue` | Get overdue tasks | ✅ |
| GET | `/tasks/due-soon` | Get tasks due soon | ✅ |

### Create Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project",
    "description": "Finish the task management system",
    "priority": "high",
    "due_date": "2025-10-15T23:59:59Z"
  }'
```

### List Tasks
```bash
# Get all tasks
curl -X GET http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>"

# Filter by status
curl -X GET "http://localhost:8080/api/v1/tasks?status=pending" \
  -H "Authorization: Bearer <jwt_token>"

# Filter by priority
curl -X GET "http://localhost:8080/api/v1/tasks?priority=high" \
  -H "Authorization: Bearer <jwt_token>"

# Pagination
curl -X GET "http://localhost:8080/api/v1/tasks?limit=5&offset=0" \
  -H "Authorization: Bearer <jwt_token>"
```

### Update Task Status
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{task_id}/status \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }'
```

### Get Task Statistics
```bash
curl -X GET http://localhost:8080/api/v1/tasks/stats \
  -H "Authorization: Bearer <jwt_token>"
```

---

## 📊 Health Check

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/health` | API health check | ❌ |

```bash
curl -X GET http://localhost:8080/health
```

---

## 📝 Data Models

### User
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

### Task
```json
{
  "id": "uuid",
  "title": "string",
  "description": "string",
  "status": "pending|in_progress|completed|cancelled",
  "priority": "low|medium|high|urgent",
  "due_date": "datetime|null",
  "user_id": "uuid",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

---

## 🔍 Query Parameters

### Task List Filtering
- `status`: `pending`, `in_progress`, `completed`, `cancelled`
- `priority`: `low`, `medium`, `high`, `urgent`
- `limit`: Number of tasks per page (default: 10)
- `offset`: Number of tasks to skip (default: 0)

### Example URLs
```
GET /tasks?status=pending&priority=high&limit=5&offset=0
GET /tasks?status=completed
GET /tasks?priority=urgent&limit=20
```

---

## 📋 Status Codes

| Code | Description |
|------|-------------|
| 200 | OK |
| 201 | Created |
| 204 | No Content |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 500 | Internal Server Error |

---

## ⚠️ Common Error Messages

- `"Authorization header required"` - Missing JWT token
- `"Invalid or expired token"` - Invalid JWT token
- `"User ID not found in context"` - Authentication context issue
- `"user with this email already exists"` - Email already registered
- `"username already taken"` - Username already taken
- `"invalid credentials"` - Wrong email/password
- `"task not found"` - Task doesn't exist
- `"access denied"` - User doesn't own the resource
- `"due date cannot be in the past"` - Invalid due date
- `"task cannot be marked as completed"` - Invalid status transition

---

## 🚀 Quick Start Workflow

1. **Register a user**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123","first_name":"Test","last_name":"User"}'
```

2. **Login to get token**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

3. **Create a task**
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"My first task","priority":"medium"}'
```

4. **List tasks**
```bash
curl -X GET http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <jwt_token>"
```

---

## 📚 Additional Resources

- **Full API Documentation**: [API_DOCUMENTATION.md](./API_DOCUMENTATION.md)
- **Swagger UI**: Open `docs.html` in your browser
- **Postman Collection**: Import `Task_Management_API.postman_collection.json`
- **OpenAPI Spec**: `swagger.yaml`

---

## 🔧 Development Tools

### Test with Postman
1. Import the Postman collection
2. Set the `base_url` variable to `http://localhost:8080/api/v1`
3. Run the "Login User" request to get a JWT token
4. The token will be automatically saved and used for other requests

### Test with Swagger UI
1. Open `docs.html` in your browser
2. Click "Authorize" and enter your JWT token
3. Test endpoints directly in the browser

### Test with cURL
Use the examples above or refer to the full documentation for more detailed examples.




