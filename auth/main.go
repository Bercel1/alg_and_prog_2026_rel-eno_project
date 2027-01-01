package main

import "context"
import "time"
import "fmt"

import "go.mongodb.org/mongo-driver/bson"
import "go.mongodb.org/mongo-driver/mongo"
import "go.mongodb.org/mongo-driver/mongo/options"

type Client struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Email     string             `bson:"email"`
	Name      string             `bson:"name"`
	CreatedAt time.Time          `bson:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"`
}

type AuthStore struct {
	Conn 	*mongo.Client
	DB		*mongo.Database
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
	
	return &AuthStore{Client: client, DB: client.Database(dbName)}, nil
}

func (s *AuthStore) Disconnect(ctx context.Context) error {
	return s.Client.Disconnect(ctx)
}

func (s *AuthStore) NewConn(ctx context.Context, email, name string) error {
	filter := bson.M{"email": email}
	
	update := bson.M{
		"$set": bson.M{
			"name": 	name, 
			"updatedAt": time.Now().UTC(),
		},
		"$setOnInsert": bson.M{
			"createdAt": time.Now().UTC(),
		},
	}
	
	_, err := s.DB.Collection("users").UpdateOne(ctx, filter, update, options.Update().SetUpsert(true),)
	
	return err
}

func (s *AuthStore) GetUser(ctx context.Context, email string) (bson.M, error) {
	var user bson.M
	err := s.DB.Collection("users").FindOne(ctx, bson.M{"email": email}).Decode(&user)
	return user, err
}

func main() {
	uri := "mongodb://localhost:27017"
	db, err := NewAuthStore(uri, "AuthDB")
	if err != nil {
		fmt.Printf("error: %v", err)
	}
	defer db.Disconnect(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.NewConn(ctx, "test@example.com", "Test User"); err != nil {
		fmt.Printf("error: %v", err)
	}

	user, err := db.GetUser(ctx, "test@example.com")
	if err != nil {
		fmt.Printf("error: %v", err)
	}
	fmt.Printf("user %v", user)
}