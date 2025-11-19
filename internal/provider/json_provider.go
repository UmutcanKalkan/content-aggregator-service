package provider

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"content-aggregator-service/internal/domain"
)

type JSONProvider struct {
	name      string
	rateLimit int
}

func NewJSONProvider() *JSONProvider {
	return &JSONProvider{
		name:      "VideoStream API",
		rateLimit: 100,
	}
}

func (p *JSONProvider) GetName() string {
	return p.name
}

func (p *JSONProvider) GetRateLimit() int {
	return p.rateLimit
}

type JSONVideoData struct {
	Items []struct {
		ID          string    `json:"id"`
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Views       int64     `json:"views"`
		Likes       int64     `json:"likes"`
		PublishedAt time.Time `json:"published_at"`
	} `json:"items"`
}

func (p *JSONProvider) FetchContents() ([]domain.ProviderContent, error) {
	mockData := p.generateMockData()

	jsonData, err := json.Marshal(mockData)
	if err != nil {
		return nil, err
	}

	var data JSONVideoData
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, err
	}

	contents := make([]domain.ProviderContent, 0, len(data.Items))
	for _, item := range data.Items {
		contents = append(contents, domain.ProviderContent{
			Title:       item.Title,
			Description: item.Description,
			Type:        domain.ContentTypeVideo,
			Views:       item.Views,
			Likes:       item.Likes,
			PublishedAt: item.PublishedAt,
		})
	}

	return contents, nil
}

func (p *JSONProvider) generateMockData() JSONVideoData {
	rand.Seed(time.Now().UnixNano())

	titles := []string{
		"Go Programming Language: Beginner's Guide",
		"Microservices Architecture with Scalable Systems",
		"NoSQL Database Management with MongoDB",
		"Docker and Kubernetes for DevOps",
		"REST API Design: Best Practices",
		"Clean Architecture in Go Projects",
		"GraphQL vs REST API Comparison",
		"Cloud Computing: AWS, Azure, GCP",
		"Message Queue for Microservices",
		"Test Driven Development with Go",
	}

	descriptions := []string{
		"Learn the fundamentals of Go programming language",
		"Discover the pros and cons of microservices architecture",
		"Modern database management techniques with MongoDB",
		"Manage your applications with container technologies",
		"Key points to consider in RESTful API design",
		"Write maintainable code with clean architecture",
		"Explore the advantages of GraphQL over REST",
		"Discover services offered by cloud platforms",
		"Using message queues for asynchronous communication",
		"Build reliable software with test-driven development",
	}

	data := JSONVideoData{}
	itemCount := 10 + rand.Intn(6)

	for i := 0; i < itemCount; i++ {
		titleIdx := rand.Intn(len(titles))
		descIdx := rand.Intn(len(descriptions))

		daysAgo := rand.Intn(180)
		publishedAt := time.Now().AddDate(0, 0, -daysAgo)

		views := int64(1000 + rand.Intn(100000))
		likes := int64(views/10) + int64(rand.Intn(500))

		data.Items = append(data.Items, struct {
			ID          string    `json:"id"`
			Title       string    `json:"title"`
			Description string    `json:"description"`
			Views       int64     `json:"views"`
			Likes       int64     `json:"likes"`
			PublishedAt time.Time `json:"published_at"`
		}{
			ID:          fmt.Sprintf("video_%d", i+1),
			Title:       titles[titleIdx],
			Description: descriptions[descIdx],
			Views:       views,
			Likes:       likes,
			PublishedAt: publishedAt,
		})
	}

	return data
}
