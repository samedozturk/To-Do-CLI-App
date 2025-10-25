package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samedozturk/To-Do-CLI-App/config"
	"github.com/samedozturk/To-Do-CLI-App/internal/storage/mongodb"
	"go.mongodb.org/mongo-driver/bson"
)

var secretKey []byte = []byte(config.GetEnv("SECRET_KEY"))

func createAccessToken(userid string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userid,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}
func verifyAccessToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secretKey, nil
	})
}

func register(w http.ResponseWriter, r *http.Request) {
	// cors

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if r.Header.Get("Authorization") != "" {
		t, err := verifyAccessToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Println("toke geçerliliği", t.Valid)
		// yönlendirme yapılacak
		return

	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var data mongodb.User
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	data.Email = strings.TrimSpace(data.Email)
	data.FullName = strings.TrimSpace(data.FullName)
	if data.FullName == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if data.Email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}
	if !strings.Contains(data.Email, "@") {
		http.Error(w, "invalid email", http.StatusBadRequest)
		return
	}
	data.CreatedAt = time.Now()
	tempUser := mongodb.User{}
	res := db.DB.Collection("users").FindOne(ctx, bson.M{"email": data.Email})
	if err := res.Decode(&tempUser); err != nil {
		fmt.Println(err.Error())
	}
	if tempUser.Email == data.Email {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("email is already taken"))
		return
	} else {
		_, err := db.DB.Collection("users").InsertOne(ctx, data)
		if err != nil {
			fmt.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("registered successfully")); err != nil {
		fmt.Println(err)
	}
	token, err := createAccessToken(data.Email)
	if err != nil {
		fmt.Println(err)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token": token,
	})

}
