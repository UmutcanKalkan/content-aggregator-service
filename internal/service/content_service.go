package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"content-aggregator-service/internal/domain"
)

type ContentService struct {
	repo           domain.ContentRepository
	scoringService *ScoringService
	providers      []domain.Provider
	mu             sync.RWMutex
	lastFetchTime  map[string]time.Time
}

func NewContentService(
	repo domain.ContentRepository,
	scoringService *ScoringService,
	providers []domain.Provider,
) *ContentService {
	return &ContentService{
		repo:           repo,
		scoringService: scoringService,
		providers:      providers,
		lastFetchTime:  make(map[string]time.Time),
	}
}

func (s *ContentService) SyncProviders() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Println("Starting provider synchronization...")

	var allErrors []error
	totalSynced := 0

	for _, provider := range s.providers {
		if !s.canFetchFromProvider(provider) {
			log.Printf("Rate limit exceeded for %s, skipping", provider.GetName())
			continue
		}

		log.Printf("Fetching from %s...", provider.GetName())

		contents, err := provider.FetchContents()
		if err != nil {
			allErrors = append(allErrors, fmt.Errorf("provider %s error: %w", provider.GetName(), err))
			continue
		}

		for _, pc := range contents {
			content := &domain.Content{
				Title:        pc.Title,
				Description:  pc.Description,
				Type:         pc.Type,
				ProviderName: provider.GetName(),
				Views:        pc.Views,
				Likes:        pc.Likes,
				ReadingTime:  pc.ReadingTime,
				Reactions:    pc.Reactions,
				PublishedAt:  pc.PublishedAt,
			}

			s.scoringService.CalculateScore(content)

			if err := s.repo.Create(content); err != nil {
				log.Printf("Failed to save content: %v", err)
				continue
			}

			totalSynced++
		}

		s.lastFetchTime[provider.GetName()] = time.Now()
		log.Printf("Synced %d contents from %s", len(contents), provider.GetName())
	}

	log.Printf("Total synced: %d contents", totalSynced)

	if len(allErrors) > 0 {
		return fmt.Errorf("errors occurred in some providers: %v", allErrors)
	}

	return nil
}

func (s *ContentService) canFetchFromProvider(provider domain.Provider) bool {
	lastFetch, exists := s.lastFetchTime[provider.GetName()]
	if !exists {
		return true
	}

	rateLimit := provider.GetRateLimit()
	minInterval := time.Minute / time.Duration(rateLimit)

	return time.Since(lastFetch) >= minInterval
}

func (s *ContentService) Search(req *domain.SearchRequest) (*domain.SearchResponse, error) {
	return s.repo.Search(req)
}

func (s *ContentService) GetContentByID(id string) (*domain.Content, error) {
	return s.repo.FindByID(id)
}

func (s *ContentService) ClearAllContents() error {
	return s.repo.DeleteAll()
}
