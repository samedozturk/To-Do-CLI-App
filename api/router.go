package api

import (
	"fmt"
	"net/http"

	"github.com/samedozturk/To-Do-CLI-App/config"
	"github.com/samedozturk/To-Do-CLI-App/internal/storage/mongodb"
	"go.mongodb.org/mongo-driver/mongo"
)

var db mongodb.MongoDB

func StartApi() {

	config.LoadEnv()
	var database *mongo.Database = mongodb.SetupDB(config.GetEnv("DB_NAME"))
	db = mongodb.MongoDB{DB: database}

	http.HandleFunc("/Register", register)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err.Error())
	}
}
