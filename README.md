# Inventory Management System

This workspace keeps the Go API and React application independent:

- [Backend](Backend/README.md): Go, Gin, GORM, and PostgreSQL
- [Frontend](Frontend/README.md): React, TypeScript, and Vite

## Run locally

1. Configure `Backend/.env` using `Backend/.env.example`, then create the PostgreSQL database configured by `DB_NAME`.
2. Start the API in a terminal:

   ```powershell
   cd Backend
   go run .
   ```

3. Install and start the frontend in another terminal:

   ```powershell
   cd Frontend
   npm install
   npm run dev
   ```

The API defaults to `http://localhost:5000`; the Vite app defaults to `http://localhost:5173`.
