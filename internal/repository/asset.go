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

func (r *AssetRepo) Upsert(ctx context.Context, asset domain.Asset) (bool, error) {
    filter := bson.M{"tagNumber": asset.TagNumber}

    update := bson.M{
        "$set": bson.M{
            "tagNumber":   asset.TagNumber,
            "name":        asset.Name,
            "category":    asset.Category,
            "description": asset.Description,
            "updatedAt":   asset.UpdatedAt,
        },
        "$setOnInsert": bson.M{
            "_id":       asset.ID,
            "createdAt": asset.CreatedAt,
        },
    }

    result, err := r.coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
    if err != nil {
        return false, err
    }

    return result.UpsertedCount > 0, nil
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

func (r *AssetRepo) FindByTagNumber(ctx context.Context, tagNumber string) (domain.Asset, error)  {
	var asset domain.Asset

	err := r.coll.FindOne(ctx, bson.M{"tagNumber": tagNumber}).Decode(&asset)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Asset{}, domain.ErrNotFound
		}
		return domain.Asset{}, err
	}
	return asset, nil
}

func (r *AssetRepo) DeleteByTagNumber(ctx context.Context, tagNumber string) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"tagNumber": tagNumber})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}