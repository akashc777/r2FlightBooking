# Flight Booking Backend Server

A production-ready backend server written in **Go** for searching and booking flights. The application supports user authentication, flight search, and booking with caching, distributed seat locking, and full-text search capabilities using **PostgreSQL**, **Redis**, and **OpenSearch**. It uses **go-chi** for routing, **sqlx** for database migrations, and **JWT** for authentication.

## Features

- **Flight Management**:

  - Add flights with details like departure/arrival times, cities, hopping cities, and pricing.
  - Search flights with filters (from/to city, date, sorting by cost/time) using OpenSearch.
  - Retrieve detailed flight information from PostgreSQL with caching.

- **User Management**:

  - User registration with hashed passwords.
  - User login with JWT-based authentication (stored in HTTP-only cookies).

- **Booking System**:

  - Book flights with distributed seat locking using Redis to prevent double bookings.
  - Create tickets and bookings with transactional integrity.

- **Optimizations**:

  - Multi-level caching (L1/L2 in-memory, Redis) for user and flight data.
  - Distributed seat locking with a 2-minute TTL using Redis.
  - Full-text search with OpenSearch for efficient flight querying.

- **Infrastructure**:
  - Dockerized services (PostgreSQL, Redis, OpenSearch, and Go server).
  - Database migrations using `sqlx-cli`.
  - Makefile for streamlined build, run, and migration commands.

## Project Structure

/flight-booking
├── /cmd
│ └── /server
│ └── main.go # Entry point for the Go server
├── /internal
│ ├── /config # Configuration loading (.env)
│ ├── /controllers # HTTP handlers for endpoints
│ ├── /db # Database connections (PostgreSQL, Redis)
│ ├── /cache # Multi-level caching (L1, L2, Redis)
│ ├── /models # Data models (Flight, User, Ticket, Booking)
│ ├── /services # Business logic for flights, users, and bookings
│ ├── /middleware # JWT authentication middleware
│ ├── /opensearch # OpenSearch client and operations
│ └── /routes # API route definitions
├── /migrations # SQL migration files for PostgreSQL
├── /data
│ ├── /postgres # Persistent volume for PostgreSQL data
│ ├── /redis # Persistent volume for Redis data
│ └── /opensearch # Persistent volume for OpenSearch data
├── Dockerfile # Dockerfile for the Go server
├── docker-compose.yml # Docker Compose for services
├── Makefile # Build, run, and migration commands
├── .env # Environment variables
└── README.md # Project documentation

## Prerequisites

- **Go**: Version 1.21 or higher
- **Docker**: For running PostgreSQL, Redis, and OpenSearch
- **Docker Compose**: For orchestrating services
- **sqlx-cli**: For database migrations (`go install github.com/launchbadge/sqlx-cli@latest`)

## Setup Instructions

1. **Clone the Repository**:
   ```bash
   git clone <repository-url>
   cd flight-booking
   ```
