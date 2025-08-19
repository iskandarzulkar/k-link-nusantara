package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Order struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	ProductID   Product            `bson:"product_id" json:"product_id"`
	MemberID    Member             `bson:"member_id" json:"member_id"`
	RecruiterID Member             `bson:"recruiter_id" json:"recruiter_id"`
	Status      bool               `bson:"status" json:"status"`
}
