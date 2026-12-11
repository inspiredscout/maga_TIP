package notes

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"regexp"
	"time"
)

func (r *Repo) List(ctx context.Context, q string, limit, skip int64) ([]Note, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if skip < 0 {
		skip = 0
	}
	filter := bson.M{}
	if q != "" {
		filter["title"] = bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
	}
	cur, e := r.col.Find(ctx, filter, options.Find().SetLimit(limit).SetSkip(skip).SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}))
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	out := []Note{}
	if e = cur.All(ctx, &out); e != nil {
		return nil, e
	}
	return out, nil
}
func (r *Repo) Update(ctx context.Context, id string, title, content *string) (Note, error) {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return Note{}, mongo.ErrNoDocuments
	}
	set := bson.M{"updatedAt": time.Now().UTC()}
	if title != nil {
		set["title"] = *title
	}
	if content != nil {
		set["content"] = *content
	}
	var n Note
	e = r.col.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": set}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&n)
	return n, e
}
func (r *Repo) Delete(ctx context.Context, id string) error {
	oid, e := primitive.ObjectIDFromHex(id)
	if e != nil {
		return mongo.ErrNoDocuments
	}
	res, e := r.col.DeleteOne(ctx, bson.M{"_id": oid})
	if e != nil {
		return e
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
