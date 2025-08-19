package service

import (
	"context"
	"errors"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductService struct {
	DB *mongo.Database
}

const collectionNameProduct = "product"

func (s *ProductService) GetAll() ([]*model.Product, error) {
	collection := s.DB.Collection(collectionNameProduct)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var products []*model.Product
	for cursor.Next(context.Background()) {
		var product model.Product
		if err := cursor.Decode(&product); err != nil {
			return nil, err
		}
		products = append(products, &product)
	}

	return products, nil
}

func (rs *ProductService) Create(product *model.Product) (*model.Product, error) {

	if product.ID.IsZero() {
		product.ID = primitive.NewObjectID()
	}

	collection := rs.DB.Collection(collectionNameProduct)
	count, err := collection.CountDocuments(context.Background(), bson.M{
		"name": product.Name,
	})

	if err != nil {
		return nil, err
	}

	if count > 0 {
		return nil, errors.New("Product name already exists")
	}

	_, err = collection.InsertOne(context.Background(), product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *ProductService) GetByID(id primitive.ObjectID) (*model.Product, error) {
	collection := s.DB.Collection(collectionNameProduct)

	var product model.Product
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&product)
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (s *ProductService) Update(id primitive.ObjectID, product *model.Product) (*model.Product, error) {
	collection := s.DB.Collection(collectionNameProduct)

	update := bson.M{
		"$set": bson.M{
			"name":  product.Name,
			"price": product.Price,
		},
	}

	_, err := collection.UpdateOne(context.Background(), bson.M{"_id": id}, update)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *ProductService) Delete(id primitive.ObjectID) error {
	collection := s.DB.Collection(collectionNameProduct)

	_, err := collection.DeleteOne(context.Background(), bson.M{"_id": id})
	return err
}
