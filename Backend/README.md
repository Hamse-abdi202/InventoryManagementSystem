# Inventory Backend

Go REST API built with Gin, GORM, and PostgreSQL.

## Requirements

- Go 1.27 or compatible
- PostgreSQL 14 or later

## Setup

From this directory, copy `.env.example` to `.env` and set the PostgreSQL credentials and JWT secrets. Keep `.env` private.

Create the database if it does not already exist:

```sql
CREATE DATABASE inventory;
```

Install dependencies and run the API:

```powershell
go mod download
go run .
```

The API listens on `PORT` (default `5000`). The health endpoint is `GET /health`. GORM applies schema migrations at startup.

## Project layout

- `handler/`: HTTP handlers and request/response orchestration
- `middleware/`: authentication and role authorization
- `routes/`: API route registration
- `dtos/`: request and response data transfer objects
- `models/`: GORM entities
- `repository/`: database access
- `service/`: business logic
- `infra/`: environment and database initialization
- `helpers/` and `constants/`: shared utilities and constants
- `documentation/`: API, database, and architecture references

## API

The API supports authentication, catalog, inventory, suppliers, customers, purchases, sales, payments, and dashboard operations.
See [API documentation](documentation/API_Documentation.md) and [database schema](documentation/Database_Schema.sql).
