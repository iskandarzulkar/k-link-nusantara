package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Invoice struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	OrderId       Order              `bson:"order_id" json:"order_id"`
	Status        bool               `bson:"status" json:"status"`
	PaymentStatus bool               `bson:"payment_status" json:"payment_status"`
}
