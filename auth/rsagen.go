package main

// Copyright 2026 Bercel1 and Рельено team. All rights reserved.
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

import "time"
import "crypto/rsa"
import "crypto/rand"
import "crypto/x509"
import "encoding/pem" 
import "crypto/sha256"
import "encoding/base64"
import "net/http"
import "context"

func RSAGenerator() (Key, error) {
	privat, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return Key{}, err
	}
	
	privat509 := x509.MarshalPKCS1PrivateKey(privat)
	privatPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privat509})
	
	public509, err := x509.MarshalPKIXPublicKey(&privat.PublicKey)
	if err != nil {
		return Key{}, err
	}
	
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public509})
	
	hash := sha256.Sum256(public509)
	kid := base64.RawURLEncoding.EncodeToString(hash[:])
	
	key := Key{PrivateKey: string(privatPEM), PublicKey: string(publicPEM), Kid: kid, CreatedAt: time.Now().UTC()}
	
	return key, nil
}

func GetJWKS(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	key, err := db.SelectKey(ctx)
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(key)
}

func (s *AuthStore) SelectKey(ctx context.Context) (Key, error) {
	var key Key
	
	err := s.DB.Collection("keys").FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "createdAt", Value: -1}})).Decode(&key)
	
	return key, err
}