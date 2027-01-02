package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "context"
import "time"
import "go.mongodb.org/mongo-driver/bson"
import "go.mongodb.org/mongo-driver/mongo"
import "go.mongodb.org/mongo-driver/mongo/options"

type Key struct {
    Kid        string    `bson:"kid"`
    PrivateKey string    `bson:"privateKey"`
    PublicKey  string    `bson:"publicKey"`
    CreatedAt  time.Time `bson:"createdAt"`
}

type AuthStore struct {
	Conn 	*mongo.Client
	DB		*mongo.Database
}

func NewAuthStore(uri, dbName string) (*AuthStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	conn, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	
	err = conn.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}
	
	return &AuthStore{Conn: conn, DB: conn.Database(dbName)}, nil
}

func (s *AuthStore) Disconnect(ctx context.Context) error {
	return s.Conn.Disconnect(ctx)
}

func (s *AuthStore) InsertConn(ctx context.Context, email, name string) (bool, error) {
	filter := bson.M{"email": email}
	
	_, err := s.SelectConn(ctx, email)
	if err == nil {
		return true, nil
	} else if err != mongo.ErrNoDocuments {
		 return false, err
	}
	
	update := bson.M{
		"$set": bson.M{
			"name": 	name, 
			"updatedAt": time.Now().UTC(),
		},
		"$setOnInsert": bson.M{
			"createdAt": time.Now().UTC(),
		},
	}
	
	_, err = s.DB.Collection("users").UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	
	return false, err
}

func (s *AuthStore) InsertKey(ctx context.Context, key Key) error {
	filter := bson.M{"kid": key.Kid}
	
	update := bson.M{
		"$setOnInsert": bson.M{
			"kid": key.Kid,
			"privateKey": key.PrivateKey,
			"publicKey": key.PublicKey,
			"createdAt": key.CreatedAt,
		},
	}
	
	_, err := s.DB.Collection("keys").UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	
	return err
}

func (s *AuthStore) SelectConn(ctx context.Context, email string) (Client, error) {
	var client Client
	err := s.DB.Collection("users").FindOne(ctx, bson.M{"email": email}).Decode(&client)
	return client, err
}