# GoLinkr - URL Shortening Service

GoLinkr is a modern, full-stack URL shortening service built with Go and React. It provides a secure, scalable platform for creating and managing shortened URLs with user authentication.

## Table of Contents

- [Project Overview](#project-overview)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
  - [Running the Application](#running-the-application)
- [Development](#development)
  - [Backend Development](#backend-development)
  - [Frontend Development](#frontend-development)
- [API Documentation](#api-documentation)
- [Contributing](#contributing)
- [Future Enhancements](#future-enhancements)

## Project Overview

GoLinkr enables users to:
- Create shortened URLs from long URLs
- Manage their shortened links
- View link analytics
- Secure authentication with JWT tokens
- Rate limiting for API protection

## Tech Stack

### Backend
| Technology | Purpose | Version |
|-----------|---------|---------|
| **Go** | Backend language | 1.21+ |
| **JWT (JSON Web Tokens)** | Authentication | - |
| **PostgreSQL/MySQL** | Database | - |
| **HTTP Standard Library** | Web framework | - |

### Frontend
| Technology | Purpose | Version |
|-----------|---------|---------|
| **React** | UI library | 18+ |
| **TypeScript** | Type-safe JavaScript | 5+ |
| **Vite** | Build tool & dev server | 5+ |
| **Tailwind CSS** | Styling framework | 3+ |
| **React Router** | Client-side routing | 6+ |

### Development Tools
| Tool | Purpose |
|------|---------|
| **ESLint** | Code quality (Frontend) |
| **Prettier** | Code formatter |
| **air** | Hot reload (Backend) |
| **golangci-lint** | Go linter |

## Architecture

### High-Level Architecture

```
┌─────────────────┐
│   React UI      │
│  (Frontend)     │
└────────┬────────┘
         │ HTTP/HTTPS
         ▼
┌──────────────────────────────┐
│   Go API Server              │
│  ├─ Auth Service             │
│  ├─ Shortener Service        │
│  ├─ Middleware               │
│  └─ Rate Limiter             │
└────────┬─────────────────────┘
         │
         ▼
┌──────────────────────────────┐
│   Database                   │
│  ├─ Users                    │
│  ├─ Links                    │
│  └─ Tokens                   │
└──────────────────────────────┘
```

### Backend Architecture

#### Auth Service
- **JWT-based authentication** with access token validation
- **Custom claims** for user information storage
- **Token store** for managing tokens
- **Middleware** for protecting routes

#### Shortener Service
- **URL shortening logic** with Base62 encoding
- **Link management** and retrieval
- **Handler layer** for HTTP endpoints

#### Database Layer
- **User model** for authentication
- **Link model** for shortened URLs
- **Connection management** with DB abstraction

#### Middleware & Utilities
- **Rate limiting** for API protection
- **Base62 encoding** for unique short codes
- **Context-based claims** for request tracking

### Frontend Architecture

#### Routing
- Single Page Application (SPA) with client-side routing
- **Pages**: Home, Dashboard
- **Route protection** for authenticated users

#### Components
- **Header** - Navigation and branding
- **Layout** - Multi-page layout wrapper
- **Logo** - Brand identity
- **Theme Toggle** - Dark/Light mode support

#### Services
- **API Service** - Backend communication layer
- **Type definitions** - TypeScript interfaces for type safety

#### State Management
- `stores/` directory reserved for future state management (Redux, Zustand, etc.)

## Project Structure

```
golinkr/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go                 # Application entry point
│   ├── internal/
│   │   ├── auth/
│   │   │   ├── claims.go               # JWT claims structure
│   │   │   ├── handlers.go             # Auth HTTP handlers
│   │   │   ├── middleware.go           # Auth middleware
│   │   │   ├── service.go              # Auth business logic
│   │   │   └── token-store.go          # Token management
│   │   ├── db/
│   │   │   └── db.go                   # Database connection
│   │   ├── models/
│   │   │   └── user.go                 # User model
│   │   └── shortener/
│   │       ├── handlers.go             # Shortener HTTP handlers
│   │       └── service.go              # Shortening logic
│   ├── pkg/
│   │   ├── encoding/
│   │   │   └── base62.go               # Base62 encoding utility
│   │   ├── middleware/
│   │   │   └── rate_limit.go           # Rate limiting middleware
│   │   └── shortener/
│   │       ├── handlers.go             # Shortener handlers
│   │       └── service.go              # Shortening service
│   ├── config/
│   │   └── load-config.go              # Configuration loader
│   ├── .env                            # Environment variables
│   ├── go.mod                          # Go module definition
│   ├── Makefile                        # Build automation
│   └── README.md                       # Backend documentation
├── frontend/
│   ├── src/
│   │   ├── main.tsx                    # React entry point
│   │   ├── App.tsx                     # Root component
│   │   ├── index.css                   # Global styles
│   │   ├── router.tsx                  # Route configuration
│   │   ├── assets/                     # Images, fonts, etc.
│   │   ├── components/
│   │   │   ├── header.tsx              # Header component
│   │   │   ├── layout.tsx              # Layout wrapper
│   │   │   ├── logo.tsx                # Logo component
│   │   │   └── theme-toggle.tsx        # Theme switcher
│   │   ├── pages/
│   │   │   ├── home.tsx                # Home page
│   │   │   └── dashboard.tsx           # Dashboard page
│   │   ├── services/
│   │   │   ├── api.ts                  # API client
│   │   │   └── types.ts                # TypeScript types
│   │   └── stores/                     # State management (future)
│   ├── public/                         # Static assets
│   ├── index.html                      # HTML template
│   ├── vite.config.ts                  # Vite configuration
│   ├── tailwind.config.ts              # Tailwind CSS config
│   ├── tsconfig.json                   # TypeScript config
│   ├── eslint.config.js                # ESLint config
│   ├── package.json                    # NPM dependencies
│   └── README.md                       # Frontend documentation
└── README.md                           # This file
```

## Getting Started

### Prerequisites

- **Node.js** 18+ and npm
- **Go** 1.21+
- **Git**
- **Database** (PostgreSQL/MySQL configured in `.env`)

### Installation

#### Backend Setup

```bash
cd backend

# Install Go dependencies
go mod download

# Install development tools (optional)
make install-tools

# Create .env file with your configuration
cp .env.example .env
# Edit .env with your database credentials and settings
```

#### Frontend Setup

```bash
cd frontend

# Install dependencies
npm install
```

### Running the Application

#### Backend

```bash
cd backend

# Development with hot reload
make dev

# Or production build
make build
make run

# Run tests
make test

# Run linter
make lint
```

#### Frontend

```bash
cd frontend

# Development server
npm run dev

# Production build
npm run build

# Preview production build
npm run preview

# Run linter
npm run lint
```

## Development

### Backend Development

#### Adding a New Feature

1. Create feature package in `internal/` or `pkg/`
2. Follow the pattern: `models.go`, `service.go`, `handlers.go`
3. Add HTTP routes in `cmd/server/main.go`
4. Write unit tests for business logic
5. Update this README with feature details

#### Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Run tests with coverage
make test-coverage
```

### Frontend Development

#### Adding a New Page

1. Create page component in `src/pages/`
2. Add route in `src/router.tsx`
3. Import and use in `src/App.tsx`
4. Implement styling with Tailwind CSS

#### Adding a New Component

1. Create component in `src/components/`
2. Use TypeScript for type safety
3. Follow React hooks conventions
4. Document component props with JSDoc

#### Environment Variables

Create `.env.local` in frontend root:

```
VITE_API_URL=http://localhost:8080
```

## API Documentation

### Authentication Endpoints

**POST** `/api/auth/register`
- Register a new user
- Body: `{ email, password }`
- Returns: User object with JWT token

**POST** `/api/auth/login`
- User login
- Body: `{ email, password }`
- Returns: JWT access token

### Shortener Endpoints

**POST** `/api/links` (Protected)
- Create shortened link
- Headers: `Authorization: Bearer <token>`
- Body: `{ originalUrl }`
- Returns: Shortened link object

**GET** `/api/links` (Protected)
- Get user's shortened links
- Headers: `Authorization: Bearer <token>`
- Returns: Array of link objects

**GET** `/s/:shortCode`
- Redirect to original URL
- Params: `shortCode`
- Returns: 301 Redirect

---

> **Note**: For detailed API documentation, see `backend/README.md`

## Contributing

### Code Style Guidelines

- **Go**: Follow [Effective Go](https://golang.org/doc/effective_go)
- **TypeScript/React**: Use ESLint and Prettier rules
- **Git**: Use descriptive commit messages

### Git Workflow

```bash
# Create feature branch
git checkout -b feature/your-feature-name

# Make changes and commit
git commit -m "feat: description of changes"

# Push to remote
git push origin feature/your-feature-name

# Create Pull Request
```

## Future Enhancements

### Phase 1 - MVP Complete
- [x] User authentication with JWT
- [x] URL shortening service
- [x] Rate limiting
- [x] Basic UI

### Phase 2 - Analytics & Monitoring
- [ ] Click tracking and analytics
- [ ] Link expiration dates
- [ ] Custom short codes
- [ ] QR code generation
- [ ] Analytics dashboard

### Phase 3 - Advanced Features
- [ ] Link groups/tags
- [ ] Bulk URL shortening
- [ ] API key management for programmatic access
- [ ] Link password protection
- [ ] Social media integration

### Phase 4 - Infrastructure & DevOps
- [ ] Docker containerization
- [ ] Kubernetes deployment
- [ ] CI/CD pipeline (GitHub Actions)
- [ ] Caching layer (Redis)
- [ ] CDN integration
- [ ] Monitoring & logging (ELK stack)

### Phase 5 - Scalability
- [ ] Database replication
- [ ] Load balancing
- [ ] Microservices architecture
- [ ] Message queue integration (RabbitMQ/Kafka)
- [ ] Distributed caching

### Phase 6 - Security
- [ ] Two-factor authentication (2FA)
- [ ] OAuth2 social login
- [ ] CORS enhanced configuration
- [ ] Input validation & sanitization
- [ ] SQL injection prevention
- [ ] Security audit logging

## Support & Documentation

- **Backend Docs**: See `backend/README.md`
- **Frontend Docs**: See `frontend/README.md`
- **Issues**: Please report via GitHub Issues
- **Discussions**: Use GitHub Discussions for ideas

---

**Last Updated**: March 20, 2026

**Maintainers**: Krupesh-21

**License**: This project is licensed under the [MIT License](LICENSE).