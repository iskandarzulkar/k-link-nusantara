package service

import (
	"context"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderService struct {
	DB *mongo.Database
}

const collectionNameOrder = "order"

func (s *OrderService) GetAll() ([]*model.Order, error) {
	collection := s.DB.Collection(collectionNameOrder)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var Orders []*model.Order
	for cursor.Next(context.Background()) {
		var Order model.Order
		if err := cursor.Decode(&Order); err != nil {
			return nil, err
		}
		Orders = append(Orders, &Order)
	}

	return Orders, nil
}

func (rs *OrderService) Create(order *model.Order) (*model.Order, error) {
	collection := rs.DB.Collection(collectionNameOrder)

	if order.ID.IsZero() {
		order.ID = primitive.NewObjectID()
	}

	_, err := collection.InsertOne(context.Background(), order)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *OrderService) GetByID(id primitive.ObjectID) (*model.Order, error) {
	collection := s.DB.Collection(collectionNameOrder)

	var Order model.Order
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&Order)
	if err != nil {
		return nil, err
	}

	return &Order, nil
}

func (s *OrderService) Update(id primitive.ObjectID, order *model.Order) (*model.Order, error) {
	collection := s.DB.Collection(collectionNameOrder)

	update := bson.M{
		"$set": bson.M{
			"product_id":   order.ProductID,
			"member_id":    order.MemberID,
			"recruiter_id": order.RecruiterID,
			"status":       order.Status,
		},
	}

	_, err := collection.UpdateOne(context.Background(), bson.M{"_id": id}, update)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *OrderService) Delete(id primitive.ObjectID) error {
	collection := s.DB.Collection(collectionNameOrder)

	_, err := collection.DeleteOne(context.Background(), bson.M{"_id": id})
	return err
}
