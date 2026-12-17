package product

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoStore keeps products in a MongoDB collection.
type MongoStore struct {
	client *mongo.Client
	coll   *mongo.Collection
}

// NewMongoStore uses the "products" collection of db and makes sure a
// unique index on sku exists, so MongoDB itself rejects duplicate SKUs.
func NewMongoStore(ctx context.Context, client *mongo.Client, db string) (*MongoStore, error) {
	coll := client.Database(db).Collection("products")
	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "sku", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("sku_unique"),
	})
	if err != nil {
		return nil, err
	}
	return &MongoStore{client: client, coll: coll}, nil
}

func (s *MongoStore) List(ctx context.Context) ([]Product, error) {
	cur, err := s.coll.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "sku", Value: 1}}))
	if err != nil {
		return nil, err
	}
	out := []Product{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *MongoStore) Get(ctx context.Context, id string) (Product, error) {
	var p Product
	err := s.coll.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (s *MongoStore) Create(ctx context.Context, p Product) (Product, error) {
	p.ID = newID()
	p.UpdatedAt = time.Now().UTC()
	_, err := s.coll.InsertOne(ctx, p)
	if mongo.IsDuplicateKeyError(err) {
		return Product{}, ErrDuplicateSKU
	}
	return p, err
}

func (s *MongoStore) Update(ctx context.Context, p Product) (Product, error) {
	p.UpdatedAt = time.Now().UTC()
	res, err := s.coll.ReplaceOne(ctx, bson.D{{Key: "_id", Value: p.ID}}, p)
	if mongo.IsDuplicateKeyError(err) {
		return Product{}, ErrDuplicateSKU
	}
	if err != nil {
		return Product{}, err
	}
	if res.MatchedCount == 0 {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (s *MongoStore) Delete(ctx context.Context, id string) error {
	res, err := s.coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// Reserve relies on a single conditional update: the filter only matches
// when stock >= qty, and $inc runs atomically on the server. No locks needed.
func (s *MongoStore) Reserve(ctx context.Context, id string, qty int64) (Product, error) {
	filter := bson.D{{Key: "_id", Value: id}, {Key: "stock", Value: bson.D{{Key: "$gte", Value: qty}}}}
	p, err := s.inc(ctx, filter, -qty)
	if errors.Is(err, ErrNotFound) {
		// Tell "no such product" apart from "not enough stock".
		if _, getErr := s.Get(ctx, id); getErr == nil {
			return Product{}, ErrInsufficientStock
		}
	}
	return p, err
}

func (s *MongoStore) Release(ctx context.Context, id string, qty int64) (Product, error) {
	return s.inc(ctx, bson.D{{Key: "_id", Value: id}}, qty)
}

func (s *MongoStore) inc(ctx context.Context, filter bson.D, delta int64) (Product, error) {
	update := bson.D{
		{Key: "$inc", Value: bson.D{{Key: "stock", Value: delta}}},
		{Key: "$set", Value: bson.D{{Key: "updatedAt", Value: time.Now().UTC()}}},
	}
	var p Product
	err := s.coll.FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (s *MongoStore) Ping(ctx context.Context) error { return s.client.Ping(ctx, nil) }
