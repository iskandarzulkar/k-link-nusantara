package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Admin struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserName string             `bson:"username" json:"username"`
	Role     string             `bson:"role" json:"role"`
	Password string             `bson:"password" json:"password"`
}
