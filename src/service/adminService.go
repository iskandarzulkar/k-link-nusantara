package service

import (
	"context"
	"errors"
	"k-link/src/middleware"
	"k-link/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	DB *mongo.Database
}

const collectionNameAdmin = "admin"

func (rs *AdminService) CreateAdmin(admin *model.Admin) (*model.Admin, error) {
	collection := rs.DB.Collection(collectionNameAdmin)

	if admin.ID.IsZero() {
		admin.ID = primitive.NewObjectID()
	}

	count, err := collection.CountDocuments(context.Background(), bson.M{
		"username": admin.UserName,
	})

	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("username already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	admin.Password = string(hashedPassword)

	_, err = collection.InsertOne(context.Background(), admin)
	if err != nil {
		return nil, err
	}

	return admin, nil
}

func (rs *AdminService) LoginAdmin(admin *model.Admin) (string, *model.Admin, error) {
	collection := rs.DB.Collection(collectionNameAdmin)

	var foundAdmin model.Admin
	err := collection.FindOne(context.Background(), bson.M{
		"username": admin.UserName,
	}).Decode(&foundAdmin)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", nil, errors.New("invalid username or password")
		}
		return "", nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(foundAdmin.Password), []byte(admin.Password))
	if err != nil {
		return "", nil, errors.New("invalid username or password")
	}

	token, err := middleware.GenerateToken(foundAdmin.ID.Hex(), foundAdmin.UserName, foundAdmin.Role)
	if err != nil {
		return "", nil, err
	}

	foundAdmin.Password = ""
	return token, &foundAdmin, nil
}
