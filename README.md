# Todo backend

This project is a **small backend API** built with **Go** and **Postgres**.  
The goal was to learn the basics of building a real backend from scratch.

---

## What this project does

- Runs an HTTP server in Go
- Connects to a Postgres database
- Stores users in a database
- Exposes simple JSON APIs to:
  - create users
  - list users
  - fetch a user by ID

---

## Tech used

- Go (`net/http`, `database/sql`)
- Postgres
- Docker (to run Postgres locally)
- Postman (to test APIs)

---

## How the system works (high level)

- Go app runs on `localhost:3333`
- Postgres runs in Docker on port `5432`
- Go connects to Postgres using a connection string
- API handlers:
  - read JSON from requests
  - run SQL queries
  - return JSON responses

---

## Database

### Users table

```sql
users
- id (int, primary key)
- email (unique)
- name
- created_at
