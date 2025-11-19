package service

import (
	"math"
	"strings"
	"time"

	"content-aggregator-service/internal/domain"
)

type ScoringService struct{}

func NewScoringService() *ScoringService {
	return &ScoringService{}
}

func (s *ScoringService) CalculateScore(content *domain.Content) {
	baseScore := s.calculateBaseScore(content)
	typeCoefficient := s.getTypeCoefficient(content.Type)
	recencyScore := s.calculateRecencyScore(content.PublishedAt)
	engagementScore := s.calculateEngagementScore(content)

	content.BaseScore = baseScore
	content.RecencyScore = recencyScore
	content.EngagementScore = engagementScore
	content.FinalScore = (baseScore * typeCoefficient) + recencyScore + engagementScore
}

func (s *ScoringService) calculateBaseScore(content *domain.Content) float64 {
	switch content.Type {
	case domain.ContentTypeVideo:
		return float64(content.Views)/1000.0 + float64(content.Likes)/100.0
	case domain.ContentTypeText:
		return float64(content.ReadingTime) + float64(content.Reactions)/50.0
	default:
		return 0
	}
}

func (s *ScoringService) getTypeCoefficient(contentType domain.ContentType) float64 {
	if contentType == domain.ContentTypeVideo {
		return 1.5
	}
	return 1.0
}

func (s *ScoringService) calculateRecencyScore(publishedAt time.Time) float64 {
	duration := time.Since(publishedAt)

	switch {
	case duration <= 7*24*time.Hour:
		return 5.0
	case duration <= 30*24*time.Hour:
		return 3.0
	case duration <= 90*24*time.Hour:
		return 1.0
	default:
		return 0.0
	}
}

func (s *ScoringService) calculateEngagementScore(content *domain.Content) float64 {
	switch content.Type {
	case domain.ContentTypeVideo:
		if content.Views == 0 {
			return 0
		}
		return (float64(content.Likes) / float64(content.Views)) * 10.0
	case domain.ContentTypeText:
		if content.ReadingTime == 0 {
			return 0
		}
		return (float64(content.Reactions) / float64(content.ReadingTime)) * 5.0
	default:
		return 0
	}
}

func (s *ScoringService) CalculateRelevanceScore(content *domain.Content, keyword string) float64 {
	if keyword == "" {
		return content.FinalScore
	}

	score := content.FinalScore

	if containsIgnoreCase(content.Title, keyword) {
		score += 10.0
	}

	if containsIgnoreCase(content.Description, keyword) {
		score += 5.0
	}

	return score
}

func containsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}

func RoundFloat(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}
