package notes

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type Repo struct{ col *mongo.Collection }

func NewRepo(d *mongo.Database) (*Repo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	col := d.Collection("notes")
	_, e := col.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "title", Value: 1}}, Options: options.Index().SetUnique(true)})
	if e != nil {
		return nil, e
	}
	return &Repo{col: col}, nil
}
func (r *Repo) Create(ctx context.Context, title, content string) (Note, error) {
	now := time.Now().UTC()
	n := Note{ID: primitive.NewObjectID(), Title: title, Content: content, CreatedAt: now, UpdatedAt: now}
	_, e := r.col.InsertOne(ctx, n)
	return n, e
}
func (r *Repo) ByID(ctx context.Context, id string) (Note, error) {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return Note{}, mongo.ErrNoDocuments
	}
	var n Note
	e = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&n)
	return n, e
}
