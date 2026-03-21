package repository

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type BaseRepository struct {
	Collection *mongo.Collection
}

func NewBaseRepository(collection *mongo.Collection) *BaseRepository {
	return &BaseRepository{Collection: collection}
}