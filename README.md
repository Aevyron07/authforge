
# AuthForge 


>
> AuthForge is designed to be a reusable authentication and authorization service that can be integrated into multiple backend applications instead of rebuilding authentication for every project.

---

##  Overview

Most backend applications require the same authentication features:

- User Registration
- Login
- JWT Authentication
- Refresh Tokens
- Email Verification
- Password Reset
- Session Management
- Authorization

AuthForge centralizes these capabilities into a reusable service following clean architecture principles.

---

#  Features

## Authentication

-  User Registration
-  Secure Login
-  JWT Access Tokens
-  Refresh Tokens
-  Refresh Token Rotation
-  Logout
-  Protected Routes

## Security

-  bcrypt Password Hashing
-  Password Validation
-  Email Validation
-  Rate Limiting (IP + Email)
-  Redis-backed Sessions
-  Email Verification
-  Password Reset
-  Session Revocation

## Infrastructure

-  Docker
-  PostgreSQL
-  Redis
-  Goose Migrations
-  Layered Architecture

## Authorization

-  Role-Based Access Control (RBAC) *(currently under implementation)*

---

#  Architecture

```text
                     Client
                        │
                 HTTP / JSON
                        │
                 Gin Router
                        │
                 Authentication
                  Middleware
                        │
                    Handlers
                        │
                    Services
                        │
                 Repositories
                 ┌──────────────┐
                 │              │
          PostgreSQL         Redis
```

---

#  Project Structure

```text
AuthForge
│
├── cmd/
├── internals/
│   ├── config/
│   ├── errs/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repositories/
│   ├── response/
│   ├── services/
│   └── utils/
│
├── migrations/
├── docker-compose.yml
└── README.md
```

---

#  Request Lifecycle

```text
HTTP Request
      │
      ▼
Handler
      │
      ▼
Service
      │
      ▼
Repository
      │
      ▼
PostgreSQL / Redis
      │
      ▼
Response
```

---

#  Authentication Flow

## Registration

```text
Register
   │
Validate Input
   │
Hash Password (bcrypt)
   │
Store User (PostgreSQL)
   │
Generate Verification Token
   │
Store Token (Redis)
   │
Send Verification Email
```

## Login

```text
Email + Password
      │
Rate Limit Check
      │
Find User
      │
Verify Password
      │
Generate JWT
      │
Generate Refresh Token
      │
Store Session (Redis)
      │
Return Tokens
```

## Refresh Token

```text
Refresh Token
      │
Lookup Redis Session
      │
Delete Old Session
      │
Create New Session
      │
Generate New JWT
      │
Return New Tokens
```

---

#  Database

## Current Tables

- users
- roles *(RBAC)*
- permissions *(RBAC)*
- user_roles *(RBAC)*
- role_permissions *(RBAC)*

---

#  Security Decisions

### Why bcrypt?

- Adaptive password hashing
- Built-in salt
- Resistant to brute-force attacks

### Why JWT?

- Stateless authentication
- Fast verification
- Easy horizontal scaling

### Why Redis?

Used for:

- Sessions
- Refresh Tokens
- Email Verification Tokens
- Password Reset Tokens
- Rate Limiting

Redis provides automatic expiration (TTL) and extremely fast lookups.

---

#  Tech Stack

| Technology | Purpose |
|------------|---------|
| Go | Backend |
| Gin | HTTP Framework |
| PostgreSQL | Primary Database |
| Redis | Cache & Session Store |
| Docker | Local Infrastructure |
| Goose | Database Migrations |
| bcrypt | Password Hashing |
| JWT | Authentication |

---

#  Current Status

## Completed

- User Registration
- Login
- JWT Authentication
- Refresh Tokens
- Refresh Rotation
- Logout
- Email Verification
- Password Reset
- Rate Limiting
- Layered Architecture
- Docker Setup
- Goose Migrations

## In Progress

- Role-Based Access Control (RBAC)

## Planned

- Redis Permission Cache
- Swagger/OpenAPI
- Unit Tests
- Integration Tests
- Structured Logging
- CI/CD
- Go SDK
- Example Integrations

---

#  Project Goal

AuthForge aims to become a reusable Identity & Access Management platform that can be integrated into applications such as:

- E-commerce
- SaaS
- Hospital Management
- ERP Systems
- Chat Applications
- URL Shorteners
- Internal Company Portals

---

#  Learning Outcomes

This project focuses on production-inspired backend engineering concepts:

- Clean Architecture
- Authentication & Authorization
- JWT
- Redis
- PostgreSQL
- Docker
- Goose Migrations
- Secure API Design
- Session Management
- Backend System Design

---

#  Author

**Merugumala Jagadeesh**

Built as a backend engineering project to explore production-grade authentication, authorization, and reusable system design in Go.

⭐ If you found this project interesting, consider giving it a star!
