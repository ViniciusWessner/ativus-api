package repository

import (
	"context"
	"errors"

	"github.com/ViniciusWessner/ativus/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AssetRepo struct {
	coll *mongo.Collection
}

func NewAssetRepo(client *mongo.Client, dbName string) *AssetRepo {
	return &AssetRepo{
		coll: client.Database(dbName).Collection("assets"),
	}
}

func (r *AssetRepo) Upsert(ctx context.Context, asset domain.Asset) error {
	filter := bson.M{"_id": asset.ID}
	update := bson.M{"$set": asset}

	_, err := r.coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}

func (r *AssetRepo) FindAll(ctx context.Context) ([]domain.Asset, error) {
	cur, err := r.coll.Find(ctx, bson.M{})

	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var assets []domain.Asset
	if err := cur.All(ctx, &assets); err != nil {
		return nil, err
	}
	return assets, nil
}

func (r *AssetRepo) FindByID(ctx context.Context, id string) (domain.Asset, error)  {
	var asset domain.Asset

	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&asset)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Asset{}, domain.ErrNotFound
		}
		return domain.Asset{}, err
	}
	return asset, nil
}