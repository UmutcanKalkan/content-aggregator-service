package provider

import (
	"encoding/xml"
	"fmt"
	"math/rand"
	"time"

	"content-aggregator-service/internal/domain"
)

type XMLProvider struct {
	name      string
	rateLimit int
}

func NewXMLProvider() *XMLProvider {
	return &XMLProvider{
		name:      "ArticleHub API",
		rateLimit: 50,
	}
}

func (p *XMLProvider) GetName() string {
	return p.name
}

func (p *XMLProvider) GetRateLimit() int {
	return p.rateLimit
}

type XMLArticleFeed struct {
	XMLName  xml.Name     `xml:"feed"`
	Articles []XMLArticle `xml:"article"`
}

type XMLArticle struct {
	ID          string `xml:"id,attr"`
	Title       string `xml:"title"`
	Description string `xml:"description"`
	ReadingTime int64  `xml:"reading_time"`
	Reactions   int64  `xml:"reactions"`
	PublishedAt string `xml:"published_at"`
}

func (p *XMLProvider) FetchContents() ([]domain.ProviderContent, error) {
	mockData := p.generateMockData()

	xmlData, err := xml.Marshal(mockData)
	if err != nil {
		return nil, err
	}

	var feed XMLArticleFeed
	if err := xml.Unmarshal(xmlData, &feed); err != nil {
		return nil, err
	}

	contents := make([]domain.ProviderContent, 0, len(feed.Articles))
	for _, article := range feed.Articles {
		publishedAt, err := time.Parse(time.RFC3339, article.PublishedAt)
		if err != nil {
			publishedAt = time.Now()
		}

		contents = append(contents, domain.ProviderContent{
			Title:       article.Title,
			Description: article.Description,
			Type:        domain.ContentTypeText,
			ReadingTime: article.ReadingTime,
			Reactions:   article.Reactions,
			PublishedAt: publishedAt,
		})
	}

	return contents, nil
}

func (p *XMLProvider) generateMockData() XMLArticleFeed {
	rand.Seed(time.Now().UnixNano())

	titles := []string{
		"SOLID Principles in Software Development",
		"Project Management with Agile Methodology",
		"Database Normalization and Indexing",
		"Secure Coding and OWASP Top 10",
		"Performance Optimization Techniques",
		"Fast Delivery with CI/CD Pipelines",
		"What is Reactive Programming?",
		"Domain Driven Design Approach",
		"Event Sourcing and CQRS Pattern",
		"API Gateway Pattern and Best Practices",
	}

	descriptions := []string{
		"Detailed explanation of SOLID principles in OOP",
		"Benefits and application methods of Agile methodology",
		"Normalization and index usage in database design",
		"Protection methods against security vulnerabilities in web apps",
		"Techniques used to improve application performance",
		"Automation of continuous integration and deployment processes",
		"Reactive programming paradigm and its use cases",
		"Managing complex systems with domain-driven design",
		"Ensuring data consistency with event sourcing pattern",
		"Managing microservices using API Gateway",
	}

	feed := XMLArticleFeed{}
	itemCount := 8 + rand.Intn(8)

	for i := 0; i < itemCount; i++ {
		titleIdx := rand.Intn(len(titles))
		descIdx := rand.Intn(len(descriptions))

		daysAgo := rand.Intn(180)
		publishedAt := time.Now().AddDate(0, 0, -daysAgo)

		readingTime := int64(5 + rand.Intn(20))
		reactions := int64(readingTime*10) + int64(rand.Intn(200))

		feed.Articles = append(feed.Articles, XMLArticle{
			ID:          fmt.Sprintf("article_%d", i+1),
			Title:       titles[titleIdx],
			Description: descriptions[descIdx],
			ReadingTime: readingTime,
			Reactions:   reactions,
			PublishedAt: publishedAt.Format(time.RFC3339),
		})
	}

	return feed
}
