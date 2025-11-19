# 🔍 Content Aggregator Service

> Modern content search engine with intelligent scoring algorithm. Built with Go, MongoDB, and Clean Architecture principles.

[![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![MongoDB](https://img.shields.io/badge/MongoDB-5.0+-47A248?style=flat&logo=mongodb)](https://www.mongodb.com/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📸 Screenshots

### Dashboard
![Dashboard Screenshot](docs/screenshot-dashboard.png)
*Modern, responsive dashboard with real-time search and filtering*

---

## ✨ Features

- 🔎 **Smart Search** - Keyword-based search with relevance scoring
- 📊 **Content Scoring** - Custom algorithm with engagement and recency factors
- 🎯 **Advanced Filtering** - Filter by content type (video/text)
- 📄 **Pagination** - Smooth navigation through large result sets
- 🔄 **Multi-Provider** - Aggregates from JSON and XML data sources
- ⚡ **Rate Limiting** - Built-in provider rate limit management
- 🎨 **Modern UI** - Clean, responsive dashboard
- 🏗️ **Clean Architecture** - Maintainable, testable codebase
- 📦 **MongoDB Storage** - Persistent data with optimized indexes

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.20+** - [Download](https://golang.org/dl/)
- **MongoDB 5.0+** - [Download](https://www.mongodb.com/try/download/community)

### Installation

```bash
# Clone repository
git clone <your-repo-url>
cd content-aggregator-service

# Install dependencies
go mod download

# Run application
go run cmd/api/main.go
```

### Access

- 🌐 **Dashboard**: http://localhost:8080
- 🔌 **API**: http://localhost:8080/api/health

---

## 📊 Scoring Algorithm

The content scoring system uses multiple factors to rank content:

```
Final Score = (Base Score × Content Type Coefficient) + Recency Score + Engagement Score
```

### Base Score Calculation

**Video Content:**
```
Base Score = (views / 1,000) + (likes / 100)
Coefficient = 1.5
Engagement = (likes / views) × 10
```

**Text Content:**
```
Base Score = reading_time + (reactions / 50)
Coefficient = 1.0
Engagement = (reactions / reading_time) × 5
```

### Recency Scoring

| Age | Score |
|-----|-------|
| < 1 week | +5 |
| < 1 month | +3 |
| < 3 months | +1 |
| Older | +0 |

### Example

**Video with 50,000 views, 2,500 likes, published 15 days ago:**

```
Base Score = (50,000 / 1,000) + (2,500 / 100) = 75
Coefficient = 1.5
Recency = 3 (within 1 month)
Engagement = (2,500 / 50,000) × 10 = 0.5

Final Score = (75 × 1.5) + 3 + 0.5 = 116.0
```

---

## 🔌 API Documentation

### Health Check

```bash
GET /api/health

Response: { "status": "healthy" }
```

### Search Contents

```bash
GET /api/contents/search?keyword=go&type=video&sort_by=popularity&page=1&page_size=10
```

**Query Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `keyword` | string | - | Search term |
| `type` | string | - | Filter by `video` or `text` |
| `sort_by` | string | `relevance` | Sort by `relevance` or `popularity` |
| `page` | int | 1 | Page number |
| `page_size` | int | 10 | Items per page (max: 100) |

**Response:**

```json
{
  "contents": [
    {
      "id": "507f1f77bcf86cd799439011",
      "title": "Go Programming Language: Beginner's Guide",
      "description": "Learn the fundamentals of Go",
      "type": "video",
      "provider_name": "VideoStream API",
      "views": 50000,
      "likes": 2500,
      "published_at": "2024-11-01T10:00:00Z",
      "base_score": 75.0,
      "recency_score": 3.0,
      "engagement_score": 0.5,
      "final_score": 116.0
    }
  ],
  "total": 25,
  "page": 1,
  "page_size": 10,
  "total_pages": 3
}
```

### Get Content by ID

```bash
GET /api/contents/{id}
```

### Sync Providers

```bash
POST /api/sync
```

### Clear All Contents

```bash
DELETE /api/contents
```

---

## 🏗️ Architecture

```
content-aggregator-service/
├── cmd/api/                # Application entry point
├── config/                 # Configuration management
├── internal/
│   ├── domain/            # Business entities and interfaces
│   ├── repository/        # Data access layer (MongoDB)
│   ├── service/           # Business logic
│   ├── provider/          # External integrations (mock APIs)
│   └── api/               # HTTP handlers and middleware
├── web/                   # Frontend dashboard
├── go.mod
└── README.md
```

### Design Principles

- **Clean Architecture** - Separation of concerns, dependency inversion
- **Repository Pattern** - Data access abstraction
- **Provider Pattern** - Extensible integration system
- **Interface-Based Design** - Easy testing and mocking

---

## 🛠️ Development

### Build

```bash
go build -o content-aggregator cmd/api/main.go
```

### Run

```bash
./content-aggregator
```

### Configuration

Environment variables:

```bash
export SERVER_PORT=8080
export MONGO_URI=mongodb://localhost:27017
export MONGO_DB=content_aggregator
```

---

## 📦 Providers

### JSON Provider (VideoStream API)
- Provides video content
- Rate limit: 100 requests/minute
- Format: JSON

### XML Provider (ArticleHub API)
- Provides text content  
- Rate limit: 50 requests/minute
- Format: XML

### Adding New Provider

Implement the `Provider` interface:

```go
type CustomProvider struct {
    name      string
    rateLimit int
}

func (p *CustomProvider) GetName() string {
    return p.name
}

func (p *CustomProvider) GetRateLimit() int {
    return p.rateLimit
}

func (p *CustomProvider) FetchContents() ([]domain.ProviderContent, error) {
    // Your implementation
    return contents, nil
}
```

Register in `main.go`:

```go
providers := []domain.Provider{
    provider.NewJSONProvider(),
    provider.NewXMLProvider(),
    provider.NewCustomProvider(), // New provider
}
```

---

## 🧪 Usage Examples

### Basic Search

```bash
# Search for "Go"
curl "http://localhost:8080/api/contents/search?keyword=go"
```

### Filter by Type

```bash
# Only videos
curl "http://localhost:8080/api/contents/search?type=video"

# Only text
curl "http://localhost:8080/api/contents/search?type=text"
```

### Sort and Paginate

```bash
# Sort by popularity, page 2, 20 items
curl "http://localhost:8080/api/contents/search?sort_by=popularity&page=2&page_size=20"
```

### Combined Query

```bash
curl "http://localhost:8080/api/contents/search?keyword=programming&type=video&sort_by=popularity&page=1&page_size=10"
```

---

## 🎨 Tech Stack

- **Backend**: Go 1.20
- **Database**: MongoDB 5.0+
- **Router**: Chi v5
- **Frontend**: Vanilla JavaScript
- **Architecture**: Clean Architecture

---

## 📝 Project Structure

**Domain Layer** (`internal/domain/`)
- Business entities (Content, Provider)
- Repository and provider interfaces
- Pure business logic, no external dependencies

**Service Layer** (`internal/service/`)
- ScoringService: Content scoring algorithm
- ContentService: Business logic orchestration

**Repository Layer** (`internal/repository/`)
- MongoDB implementation
- Data persistence and retrieval

**Provider Layer** (`internal/provider/`)
- External API integrations
- Mock providers for testing

**API Layer** (`internal/api/`)
- HTTP handlers
- Request/response processing
- Middleware

---

## 🤝 Contributing

This project follows Clean Architecture principles. When contributing:

1. Keep domain layer pure (no external dependencies)
2. Use interfaces for all external dependencies
3. Write tests for business logic
4. Follow Go best practices

---

## 📄 License

This project is a case study for **Wingie Enuygun Group**.

---

## 🔗 Links

- [Go Documentation](https://golang.org/doc/)
- [MongoDB Docs](https://docs.mongodb.com/)
- [Chi Router](https://github.com/go-chi/chi)

---

## 🎯 Future Improvements

- [ ] Redis caching layer
- [ ] Elasticsearch integration
- [ ] User authentication
- [ ] Favorites/bookmarks
- [ ] Real-time updates (WebSocket)
- [ ] Docker deployment
- [ ] CI/CD pipeline
- [ ] Unit tests
- [ ] Integration tests

---

**Made with ❤️ using Go and Clean Architecture**

---

## 📞 Support

For questions or issues, please open an issue on GitHub.

---

### Quick Commands

```bash
# Start server
go run cmd/api/main.go

# Build
go build -o content-aggregator cmd/api/main.go

# Test API
curl http://localhost:8080/api/health

# Sync providers
curl -X POST http://localhost:8080/api/sync

# Search
curl "http://localhost:8080/api/contents/search?keyword=go"
```

Happy coding! 🚀
