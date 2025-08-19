package service

import (
	"context"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MemberService struct {
	DB *mongo.Database
}

const collectionNameMember = "member"

func (s *MemberService) GetAll() ([]*model.Member, error) {
	collection := s.DB.Collection(collectionNameMember)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var Members []*model.Member
	for cursor.Next(context.Background()) {
		var Member model.Member
		if err := cursor.Decode(&Member); err != nil {
			return nil, err
		}
		Members = append(Members, &Member)
	}

	return Members, nil
}

func (rs *MemberService) Create(Member *model.Member) (*model.Member, error) {
	collection := rs.DB.Collection(collectionNameMember)

	if Member.ID.IsZero() {
		Member.ID = primitive.NewObjectID()
	}

	_, err := collection.InsertOne(context.Background(), Member)
	if err != nil {
		return nil, err
	}

	return Member, nil
}

func (s *MemberService) GetByID(id primitive.ObjectID) (*model.Member, error) {
	collection := s.DB.Collection(collectionNameMember)

	var Member model.Member
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&Member)
	if err != nil {
		return nil, err
	}

	return &Member, nil
}

func (s *MemberService) Update(id primitive.ObjectID, Member *model.Member) (*model.Member, error) {
	collection := s.DB.Collection(collectionNameMember)

	update := bson.M{
		"$set": bson.M{
			"nama_member": Member.NamaMember,
			"alamat":      Member.Alamat,
			"no_ktp":      Member.NoKTP,
			"ttl":         Member.TTL,
			"bank":        Member.Bank,
		},
	}

	_, err := collection.UpdateOne(context.Background(), bson.M{"_id": id}, update)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *MemberService) Delete(id primitive.ObjectID) error {
	collection := s.DB.Collection(collectionNameMember)

	_, err := collection.DeleteOne(context.Background(), bson.M{"_id": id})
	return err
}
