package main

import "context"
import "time"

import "go.mongodb.org/mongo-driver/bson"
import "go.mongodb.org/mongo-driver/mongo"
import "go.mongodb.org/mongo-driver/mongo/options"

type AuthStore struct {
	Client 	*mongo.Client
	db		*mongo.Database
}

func NewAuthStore(uri, dbName string) (*AuthStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}
	
	return &AuthStore{...}, nil
}

func (s *AuthStore) Disconnect(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func (s *AuthStore) NewUser(ctx context.Context, email, name string) error {
	filter := bson.M{"email": email}
	
	update := bson.M{
		"$set": bson.M{
			"name": 	name, 
			"updatedAt": time.Now().UTC(),
		},
		"$setonInsert": bson.M{
			"createdAt": time.Now().UTC(),
		},
	}
	
	_, err := s.db.Collection("users").UpdateOne(ctx, filter, update, options.Update().SetUpsert(true),)
	
	return err
}

func main() {
	
}