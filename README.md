# E-Commerce Product Catalog Microservice

A scalable product catalog API built with Go, designed for e-commerce platforms. Features product management, full-text search, Redis caching, and JWT authentication.

## Architecture

```
┌─────────────────────────────────────────────────┐
│            API Gateway (Kong/Nginx)             │
└────────────┬────────────────────────────────────┘
             │
   ┌─────────┴──────────┐
   │                    │
┌──▼──────────┐  ┌──────▼─────────┐
│  Product    │  │  Search         │
│  Service    │  │  Service        │
│  (Go)       │  │  (Go)          │
└──┬──────────┘  └──────┬─────────┘
   │                    │
┌──▼──────────┐  ┌──────▼─────────┐
│ PostgreSQL  │  │  Redis Cache   │
│ (Products)  │  │  (Full-text)   │
└─────────────┘  └────────────────┘
```

## Features

- **Product Management**: CRUD operations for products
- **Category Management**: List categories, products by category
- **Search & Filtering**: Full-text search with price range, category filters
- **Caching**: Redis caching for products, search results, category listings
- **Authentication**: JWT-based auth with registration and login
- **Authorization**: Product owners can update/delete their products

## Tech Stack

- **Language**: Go 1.21
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **API**: Gin framework
- **Testing**: Go test + Testify

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose (for full stack)
- PostgreSQL 15 (if running locally)
- Redis 7 (optional - uses noop cache if unavailable)

### Using Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api

# API available at http://localhost:8080
```

### Local Development

```bash
# Copy environment template
cp .env.example .env

# Edit .env with your database credentials

# Run migrations (automatic on startup)
# Start PostgreSQL and Redis, or the API will use noop cache

# Run the API
make run
# or
go run ./cmd/api
```

## API Endpoints

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login (returns JWT) |
| GET | `/api/v1/users/me` | Get current user (protected) |

### Products
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/products` | List products (paginated) |
| GET | `/api/v1/products/:id` | Get product details |
| POST | `/api/v1/products` | Create product (protected) |
| PUT | `/api/v1/products/:id` | Update product (owner only) |
| DELETE | `/api/v1/products/:id` | Delete product (owner only) |

### Search
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/search` | Search with q, category, price_min, price_max |

### Categories
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/categories` | List categories |
| GET | `/api/v1/categories/:id/products` | Products by category |

### Query Parameters

**Products list**: `?page=1&limit=20&sort=price&order=asc&category=uuid&status=active`

**Search**: `?q=iphone&category=uuid&price_min=100&price_max=500&sort=price&order=asc&page=1&limit=20`

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | PostgreSQL host |
| DB_PORT | 5432 | PostgreSQL port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | product_catalog | Database name |
| REDIS_ADDR | localhost:6379 | Redis address |
| JWT_SECRET | (required in prod) | JWT signing secret |
| PORT | 8080 | Server port |

## Project Structure

```
ebay-product-catalog-api/
├── cmd/api/main.go          # Application entry point
├── internal/
│   ├── models/              # Data models
│   ├── handlers/            # HTTP handlers
│   ├── services/            # Business logic
│   ├── repository/postgres/ # Data access
│   ├── middleware/          # Auth, logging, rate limit
│   ├── cache/               # Redis cache
│   └── config/              # Configuration
├── migrations/              # SQL migrations
├── scripts/                 # Seed data
├── docker-compose.yml
├── Dockerfile
└── Makefile
```

## Seeding Categories

To add sample categories, run the seed script against your database:

```bash
# With Docker
docker-compose exec postgres psql -U postgres -d product_catalog -c "INSERT INTO categories (id, name, slug, description) VALUES ('11111111-1111-1111-1111-111111111111', 'Electronics', 'electronics', 'Electronic devices') ON CONFLICT (slug) DO NOTHING;"
```

## Testing

```bash
go test -v ./...
go test -cover ./...
```

## License

MIT
