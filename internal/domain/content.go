package domain

import (
	"time"
)

// ContentType içerik türünü temsil eder
type ContentType string

const (
	ContentTypeVideo ContentType = "video"
	ContentTypeText  ContentType = "text"
)

// Content ana içerik modelidir
type Content struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Type         ContentType `json:"type"`
	ProviderID   string      `json:"provider_id"`
	ProviderName string      `json:"provider_name"`

	// Video özellikleri
	Views int64 `json:"views,omitempty"`
	Likes int64 `json:"likes,omitempty"`

	// Text özellikleri
	ReadingTime int64 `json:"reading_time,omitempty"` // dakika cinsinden
	Reactions   int64 `json:"reactions,omitempty"`

	// Ortak özellikler
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Skorlar
	BaseScore       float64 `json:"base_score"`
	RecencyScore    float64 `json:"recency_score"`
	EngagementScore float64 `json:"engagement_score"`
	FinalScore      float64 `json:"final_score"`
}

type SearchRequest struct {
	Keyword     string      `json:"keyword"`
	ContentType ContentType `json:"content_type,omitempty"`
	SortBy      string      `json:"sort_by"`
	Page        int         `json:"page"`
	PageSize    int         `json:"page_size"`
}

type SearchResponse struct {
	Contents   []Content `json:"contents"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalPages int       `json:"total_pages"`
}

type ContentRepository interface {
	Create(content *Content) error
	Update(content *Content) error
	FindByID(id string) (*Content, error)
	Search(req *SearchRequest) (*SearchResponse, error)
	DeleteAll() error
}

type ProviderContent struct {
	Title       string
	Description string
	Type        ContentType
	Views       int64
	Likes       int64
	ReadingTime int64
	Reactions   int64
	PublishedAt time.Time
}

type Provider interface {
	GetName() string
	FetchContents() ([]ProviderContent, error)
	GetRateLimit() int
}
