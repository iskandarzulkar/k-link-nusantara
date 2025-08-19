package service

import (
	"context"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type InvoiceService struct {
	DB *mongo.Database
}

const collectionNameInvoice = "invoice"

func (s *InvoiceService) GetAll() ([]*model.Invoice, error) {
	collection := s.DB.Collection(collectionNameInvoice)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var Invoices []*model.Invoice
	for cursor.Next(context.Background()) {
		var Invoice model.Invoice
		if err := cursor.Decode(&Invoice); err != nil {
			return nil, err
		}
		Invoices = append(Invoices, &Invoice)
	}

	return Invoices, nil
}

func (rs *InvoiceService) Create(invoice *model.Invoice) (*model.Invoice, error) {
	collection := rs.DB.Collection(collectionNameInvoice)

	if invoice.ID.IsZero() {
		invoice.ID = primitive.NewObjectID()
	}

	_, err := collection.InsertOne(context.Background(), invoice)
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

func (s *InvoiceService) GetByID(id primitive.ObjectID) (*model.Invoice, error) {
	collection := s.DB.Collection(collectionNameInvoice)

	var Invoice model.Invoice
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&Invoice)
	if err != nil {
		return nil, err
	}

	return &Invoice, nil
}

func (s *InvoiceService) Update(id primitive.ObjectID, invoice *model.Invoice) (*model.Invoice, error) {
	collection := s.DB.Collection(collectionNameInvoice)

	update := bson.M{
		"$set": bson.M{
			"order_id":       invoice.OrderId,
			"status":         invoice.Status,
			"payment_status": invoice.PaymentStatus,
		},
	}

	_, err := collection.UpdateOne(context.Background(), bson.M{"_id": id}, update)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *InvoiceService) Delete(id primitive.ObjectID) error {
	collection := s.DB.Collection(collectionNameInvoice)

	_, err := collection.DeleteOne(context.Background(), bson.M{"_id": id})
	return err
}
