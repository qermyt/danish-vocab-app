# Danish-English Vocabulary Learning App

A single-page web application for learning Danish-English vocabulary. Users are presented with a Danish word and must type the corresponding English translation.

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- [Go](https://golang.org/dl/) 1.21 or later
- [Node.js](https://nodejs.org/) 18 or later

## Project Structure

```
├── frontend/          # React app (Vite)
├── backend/           # Go API server
├── docker-compose.yml # PostgreSQL for local dev
└── README.md          # This file
```

## Getting Started

### 1. Start the Database

```bash
docker-compose up -d
```

This starts a PostgreSQL container and automatically runs the migration script to create the `words` table with 100 Danish-English word pairs.

### 2. Start the Backend

```bash
cd backend
go mod download
go run main.go
```

The API server runs on http://localhost:8080

### 3. Start the Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on http://localhost:5173

### 4. Open the App

Navigate to http://localhost:5173 in your browser.

## API Endpoints

| Method | Endpoint     | Description                          |
|--------|--------------|--------------------------------------|
| GET    | /api/word    | Returns a random Danish word         |
| POST   | /api/check   | Validates user's English translation |

### GET /api/word

Response:
```json
{
  "id": 1,
  "danish": "hund"
}
```

### POST /api/check

Request:
```json
{
  "word_id": 1,
  "answer": "dog"
}
```

Response (correct):
```json
{
  "correct": true
}
```

Response (incorrect):
```json
{
  "correct": false,
  "correct_answer": "dog"
}
```

## Database Connection

| Property | Value        |
|----------|--------------|
| Host     | localhost    |
| Port     | 5433         |
| Database | vocabulary   |
| User     | vocab_user   |
| Password | vocab_pass   |

Connection string:
```
postgres://vocab_user:vocab_pass@localhost:5433/vocabulary?sslmode=disable
```

## Stopping the Application

```bash
# Stop the database
docker-compose down

# To also remove the data volume
docker-compose down -v
```
