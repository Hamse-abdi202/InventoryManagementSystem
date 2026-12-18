# Inventory Management System – Backend

## Overview

The Inventory Management System Backend is a RESTful API developed using Go (Golang). It provides the server-side functionality for managing inventory operations, handling business logic, processing API requests, and communicating with a PostgreSQL database.

The project follows a layered architecture to ensure clean code, separation of concerns, maintainability, security, and scalability.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go (Golang) | Backend programming language |
| Gin | HTTP web framework |
| GORM | Object Relational Mapping |
| PostgreSQL | Relational database |
| REST API | Client-server communication |
| godotenv | Environment configuration |

## Project Structure

```text
Backend/
│
├── dtos/
│
├── handler/
│
├── helpers/
│
├── infra/
│
├── models/
│
├── repo/
│
├── service/
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

### Architecture Responsibilities

| Directory | Responsibility |
|---|---|
| `dtos/` | Defines request and response data structures |
| `handler/` | Handles incoming HTTP requests and responses |
| `helpers/` | Contains reusable helper functions |
| `infra/` | Handles infrastructure and application configuration |
| `models/` | Defines database models and entities |
| `repo/` | Handles database operations |
| `service/` | Contains business logic |
| `main.go` | Application entry point |

## Prerequisites

Before running the backend, make sure you have installed:

- Go 1.22 or later
- PostgreSQL
- Git

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/Hamse-abdi202/InventoryManagementSystem.git
```

Navigate to the backend directory:

```bash
cd InventoryManagementSystem/Backend
```

### 2. Environment Configuration

Create a `.env` file in the backend root directory.

Configure your database and application settings:

```env
PORT=5000

DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_PORT=5432
DB_NAME=inventory_management
```

Replace the example database credentials with your actual PostgreSQL configuration.

**Important:** Never commit your `.env` file or expose database credentials in a public repository.

### 3. Create PostgreSQL Database

Open PostgreSQL or pgAdmin and create your database:

```sql
CREATE DATABASE inventory_management;
```

### 4. Install Dependencies

Download the required Go modules:

```bash
go mod download
```

### 5. Run the Application

Start the backend server:

```bash
go run .
```

The API server will run on the port configured in your `.env` file.

## Backend Architecture

The backend uses a layered architecture:

```text
HTTP Request
     |
     v
  Handler
     |
     v
  Service
     |
     v
 Repository
     |
     v
 PostgreSQL
```

### Request Flow

1. The Handler receives incoming HTTP requests.
2. The Service processes business rules and application logic.
3. The Repository communicates with the database.
4. PostgreSQL stores and retrieves application data.
5. The response is returned to the client through the Handler.

## Database Management

PostgreSQL is used as the primary database.

GORM is responsible for object-relational mapping and database interactions between Go models and PostgreSQL tables.

## API Documentation

The backend exposes RESTful API endpoints for communication with client applications.

For API testing, you can use:

- Postman
- Insomnia
- cURL

Refer to the registered routes in the backend source code for the available endpoints and HTTP methods.

## Security and Development Practices

- Environment-based configuration.
- Separation of business logic and database operations.
- Reusable helper functions.
- Structured request and response handling.
- Clean architecture principles.
- PostgreSQL database integration.
- Maintainable and scalable code organization.

## Error Handling

The application uses centralized handler and helper responsibilities to keep HTTP request processing organized and consistent.

## Author

**Hamse Abdirahman**

GitHub: [Hamse-abdi202](https://github.com/Hamse-abdi202)

## Repository

[InventoryManagementSystem – GitHub](https://github.com/Hamse-abdi202/InventoryManagementSystem)

---

**Built with Go, Gin, GORM, and PostgreSQL.**