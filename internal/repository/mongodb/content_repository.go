package mongodb

import (
	"context"
	"errors"
	"time"

	"content-aggregator-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ContentRepository struct {
	collection *mongo.Collection
}

func NewContentRepository(db *mongo.Database) *ContentRepository {
	collection := db.Collection("contents")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "title", Value: "text"},
			{Key: "description", Value: "text"},
		},
	})

	collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "type", Value: 1}},
	})

	collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "final_score", Value: -1}},
	})

	return &ContentRepository{
		collection: collection,
	}
}

func (r *ContentRepository) Create(content *domain.Content) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	now := time.Now()
	content.CreatedAt = now
	content.UpdatedAt = now

	result, err := r.collection.InsertOne(ctx, content)
	if err != nil {
		return err
	}

	content.ID = result.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

func (r *ContentRepository) Update(content *domain.Content) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	content.UpdatedAt = time.Now()

	objectID, err := primitive.ObjectIDFromHex(content.ID)
	if err != nil {
		return err
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": content}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("content not found")
	}

	return nil
}

func (r *ContentRepository) FindByID(id string) (*domain.Content, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var content domain.Content
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&content)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("content not found")
		}
		return nil, err
	}

	return &content, nil
}

func (r *ContentRepository) Search(req *domain.SearchRequest) (*domain.SearchResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{}

	if req.Keyword != "" {
		filter["$or"] = []bson.M{
			{"title": bson.M{"$regex": primitive.Regex{Pattern: req.Keyword, Options: "i"}}},
			{"description": bson.M{"$regex": primitive.Regex{Pattern: req.Keyword, Options: "i"}}},
		}
	}

	if req.ContentType != "" {
		filter["type"] = req.ContentType
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	sortField := "final_score"
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	skip := int64((page - 1) * pageSize)
	limit := int64(pageSize)

	opts := options.Find().
		SetSort(bson.D{{Key: sortField, Value: -1}}).
		SetSkip(skip).
		SetLimit(limit)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var contents []domain.Content
	if err = cursor.All(ctx, &contents); err != nil {
		return nil, err
	}

	if contents == nil {
		contents = []domain.Content{}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &domain.SearchResponse{
		Contents:   contents,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *ContentRepository) DeleteAll() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection.DeleteMany(ctx, bson.M{})
	return err
}
