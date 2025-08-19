package service

import (
	"context"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AktivasiService struct {
	DB *mongo.Database
}

const collectionNameAktivasi = "Paket"

func (s *AktivasiService) GetAll() ([]*model.Aktivasi, error) {
	collection := s.DB.Collection(collectionNameAktivasi)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var Aktivasis []*model.Aktivasi
	for cursor.Next(context.Background()) {
		var Aktivasi model.Aktivasi
		if err := cursor.Decode(&Aktivasi); err != nil {
			return nil, err
		}
		Aktivasis = append(Aktivasis, &Aktivasi)
	}

	return Aktivasis, nil
}

func (rs *AktivasiService) Create(Aktivasi *model.Aktivasi) (*model.Aktivasi, error) {
	collection := rs.DB.Collection(collectionNameAktivasi)

	if Aktivasi.ID.IsZero() {
		Aktivasi.ID = primitive.NewObjectID()
	}

	_, err := collection.InsertOne(context.Background(), Aktivasi)
	if err != nil {
		return nil, err
	}

	return Aktivasi, nil
}

func (s *AktivasiService) GetByID(id primitive.ObjectID) (*model.Aktivasi, error) {
	collection := s.DB.Collection(collectionNameAktivasi)

	var Aktivasi model.Aktivasi
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&Aktivasi)
	if err != nil {
		return nil, err
	}

	return &Aktivasi, nil
}

func (s *AktivasiService) Update(id primitive.ObjectID, Aktivasi *model.Aktivasi) (*model.Aktivasi, error) {
	collection := s.DB.Collection(collectionNameAktivasi)

	update := bson.M{
		"$set": bson.M{
			"wilayah":        Aktivasi.Wilayah,
			"paket_aktivasi": Aktivasi.PaketAktivasi,
			"level":          Aktivasi.Level,
			"price":          Aktivasi.Price,
		},
	}

	_, err := collection.UpdateOne(context.Background(), bson.M{"_id": id}, update)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *AktivasiService) Delete(id primitive.ObjectID) error {
	collection := s.DB.Collection(collectionNameAktivasi)

	_, err := collection.DeleteOne(context.Background(), bson.M{"_id": id})
	return err
}
