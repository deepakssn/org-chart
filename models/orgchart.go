package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type OrgChart struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Title string             `bson:"title"`
	Data  string             `bson:"data"`
}
