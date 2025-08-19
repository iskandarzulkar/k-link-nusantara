package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Aktivasi struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Wilayah       string             `bson:"wilayah" json:"wilayah"`
	PaketAktivasi string             `bson:"paket_aktivasi" json:"paket_aktivasi"`
	Level         string             `bson:"level" json:"level"`
	Price         int64              `bson:"price" json:"price"`
}
