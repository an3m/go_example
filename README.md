# Task Management System

A complete full-stack task management application built with Go (Gin) backend and React frontend, following clean architecture principles.

## 🚀 Features

### Backend (Go)
- **Clean Architecture**: Domain-driven design with clear separation of concerns
- **RESTful API**: Complete CRUD operations for tasks and users
- **Authentication**: JWT-based authentication and authorization
- **Database**: PostgreSQL with GORM for data persistence
- **Testing**: Comprehensive unit tests with mocks
- **Middleware**: CORS, logging, authentication, and error handling
- **Configuration**: Environment-based configuration management

### Frontend (React)
- **Modern UI**: Clean and responsive user interface
- **Authentication**: Login/register with JWT token management
- **Task Management**: Create, read, update, delete tasks
- **Dashboard**: Task statistics and overview
- **Filtering**: Filter tasks by status and priority
- **Real-time Updates**: Status updates and notifications
- **Responsive Design**: Works on desktop and mobile devices

### DevOps
- **Docker**: Multi-stage builds for optimized containers
- **Docker Compose**: Complete development environment setup
- **Nginx**: Reverse proxy with load balancing and SSL support
- **Health Checks**: Container health monitoring
- **Makefile**: Development automation commands

## 🏗️ Architecture

### Clean Architecture Layers

```
├── cmd/                    # Application entry points
├── internal/
│   ├── config/            # Configuration management
│   ├── domain/            # Business logic and entities
│   │   ├── entities/      # Domain models
│   │   ├── repositories/  # Repository interfaces
│   │   └── services/      # Business logic services
│   └── infrastructure/    # External concerns
│       ├── database/      # Database configuration
│       ├── handlers/      # HTTP handlers
│       ├── middleware/    # HTTP middleware
│       └── repositories/  # Repository implementations
└── frontend/              # React application
```

### Key Principles Applied

1. **SOLID Principles**: Single responsibility, open/closed, Liskov substitution, interface segregation, dependency inversion
2. **Dependency Injection**: Loose coupling through interfaces
3. **Repository Pattern**: Data access abstraction
4. **Service Layer**: Business logic encapsulation
5. **Clean Separation**: Domain logic isolated from infrastructure concerns

## 🛠️ Technology Stack

### Backend
- **Go 1.21**: Programming language
- **Gin**: HTTP web framework
- **GORM**: ORM for database operations
- **PostgreSQL**: Primary database
- **JWT**: Authentication tokens
- **bcrypt**: Password hashing

### Frontend
- **React 18**: UI framework
- **React Router**: Client-side routing
- **Axios**: HTTP client
- **React Toastify**: Notifications
- **CSS3**: Styling with modern features

### DevOps
- **Docker**: Containerization
- **Docker Compose**: Multi-container orchestration
- **Nginx**: Web server and reverse proxy
- **Make**: Build automation

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Node.js 18+
- Docker & Docker Compose
- Make (optional, for using Makefile commands)

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd task-management-system
   ```

2. **Set up environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

3. **Start with Docker Compose (Recommended)**
   ```bash
   docker-compose up -d
   ```

4. **Or run locally**
   ```bash
   # Backend
   make deps
   make run
   
   # Frontend (in another terminal)
   make frontend-install
   make frontend-start
   ```

### Access the Application

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Documentation**: http://localhost:8080/health

## 📚 API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - User login

### Users (Protected)
- `GET /api/v1/users/profile` - Get user profile
- `PUT /api/v1/users/profile` - Update user profile
- `PUT /api/v1/users/password` - Change password
- `DELETE /api/v1/users/account` - Deactivate account

### Tasks (Protected)
- `GET /api/v1/tasks` - List tasks (with filtering)
- `POST /api/v1/tasks` - Create new task
- `GET /api/v1/tasks/:id` - Get task by ID
- `PUT /api/v1/tasks/:id` - Update task
- `PATCH /api/v1/tasks/:id/status` - Update task status
- `DELETE /api/v1/tasks/:id` - Delete task
- `GET /api/v1/tasks/stats` - Get task statistics
- `GET /api/v1/tasks/overdue` - Get overdue tasks
- `GET /api/v1/tasks/due-soon` - Get tasks due soon

## 🧪 Testing

### Backend Tests
```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific test package
go test ./internal/domain/services/...
```

### Frontend Tests
```bash
# Run frontend tests
make frontend-test
```

## 🐳 Docker Commands

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild and start
docker-compose up -d --build

# Run specific service
docker-compose up -d postgres
```

## 🔧 Development Commands

```bash
# Install dependencies
make deps
make frontend-install

# Run development servers
make run              # Backend
make frontend-start   # Frontend

# Build for production
make build
make frontend-build

# Code quality
make fmt              # Format Go code
make lint             # Lint Go code

# Clean up
make clean            # Clean Go artifacts
make clean-all        # Clean everything
```

## 📁 Project Structure

```
task-management-system/
├── cmd/
│   └── server/           # Application entry point
├── internal/
│   ├── config/           # Configuration
│   ├── domain/           # Business logic
│   │   ├── entities/     # Domain models
│   │   ├── repositories/ # Repository interfaces
│   │   └── services/     # Business services
│   └── infrastructure/   # External concerns
│       ├── database/     # Database setup
│       ├── handlers/     # HTTP handlers
│       ├── middleware/   # HTTP middleware
│       └── repositories/ # Repository implementations
├── frontend/             # React application
│   ├── public/           # Static files
│   ├── src/              # Source code
│   │   ├── components/   # React components
│   │   ├── contexts/     # React contexts
│   │   ├── pages/        # Page components
│   │   └── services/     # API services
│   └── package.json      # Dependencies
├── docker-compose.yml    # Docker services
├── Dockerfile           # Backend container
├── Makefile            # Build automation
└── README.md           # This file
```

## 🔒 Security Features

- **Password Hashing**: bcrypt with salt
- **JWT Authentication**: Secure token-based auth
- **CORS Protection**: Configurable cross-origin policies
- **Input Validation**: Request validation and sanitization
- **Rate Limiting**: API rate limiting with Nginx
- **Security Headers**: XSS, CSRF, and other protections

## 🚀 Deployment

### Production Deployment

1. **Environment Setup**
   ```bash
   # Set production environment variables
   export GIN_MODE=release
   export JWT_SECRET=your-production-secret
   export DB_PASSWORD=your-secure-password
   ```

2. **Build and Deploy**
   ```bash
   # Build production images
   docker-compose -f docker-compose.prod.yml build
   
   # Deploy to production
   docker-compose -f docker-compose.prod.yml up -d
   ```

3. **SSL Configuration**
   - Update `nginx.conf` with SSL certificates
   - Configure domain names
   - Set up Let's Encrypt or other SSL provider

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://gin-gonic.com/)
- [React](https://reactjs.org/)
- [GORM](https://gorm.io/)
- [PostgreSQL](https://www.postgresql.org/)
- [Docker](https://www.docker.com/)

## 📞 Support

For support, email support@example.com or create an issue in the repository.




