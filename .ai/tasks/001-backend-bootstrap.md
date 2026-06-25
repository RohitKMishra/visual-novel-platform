# Task: Backend Bootstrap


Goal:

Create initial Go backend structure.


Read:

AI_CONTEXT.md
docs/02_ARCHITECTURE.md


Requirements:


Create:

backend/


folders:


cmd/api

internal/config

internal/database

internal/middleware

internal/server

pkg/logger



Setup:

- Go modules
- Gin server
- Environment config
- Health endpoint


Endpoint:


GET /health


Response:


{
 "status":"ok"
}


Do not implement:

- Auth
- Database tables
- Redis


Follow clean architecture.
