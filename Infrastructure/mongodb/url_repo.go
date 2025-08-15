package mongodb

// Interface -> Struct -> Constructor-function -> Implementation
import (
	"context"
	domain "urlshortener/Domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Interface in repo used by the usecase every function needed
type IURLRepository interface {
	Create(ctx context.Context, link *domain.ShortLink) (*domain.ShortLink, error)
	FindByShortCode(ctx context.Context, short_code string) (*domain.ShortLink, error)
	IncrementClickCount(ctx context.Context, short_code string) error
}

// struct to hold the collecton
type mongoURLRepository struct { //mongoURLRepository is db worker
	collection *mongo.Collection // object that have all the mongodb methods such as InsertOne()
}

// function to create collection
func NewURLRepository(db *mongo.Database) IURLRepository {
	return &mongoURLRepository{
		collection: db.Collection("shortlinks"),
	}
}
func (r *mongoURLRepository) Create(ctx context.Context, link *domain.ShortLink) (*domain.ShortLink, error) {
	result, err := r.collection.InsertOne(ctx, link) // the db operation
	if err != nil {
		return nil, err
	}
	link.ID = result.InsertedID.(primitive.ObjectID)
	return link, nil
}
func (r *mongoURLRepository) FindByShortCode(ctx context.Context, short_code string) (*domain.ShortLink, error) {
	var link domain.ShortLink
	filter := bson.M{"short_code": short_code}

	err := r.collection.FindOne(ctx, filter).Decode(&link)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		} else {
			return nil, err
		}
	}
	return &link, nil
}
func (r *mongoURLRepository) IncrementClickCount(ctx context.Context, short_code string) error {
	filter := bson.M{"short_code": short_code}
	update := bson.M{
		"$inc": bson.M{"count_click": 1},
	}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}
