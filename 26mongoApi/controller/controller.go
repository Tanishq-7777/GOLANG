package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Tanishq-7777/mongoApi/model"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)
const connectionString = "mongodb+srv://tanishq:tani%401947@postman.td0ahhz.mongodb.net/"
var collection *mongo.Collection;
//connect with mongodb

func Connect() *mongo.Client {
	//this method only runs very first time

	clientOpetion := options.Client().ApplyURI(connectionString)

	//connect 
	client,err := mongo.Connect(clientOpetion)

	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("MongoDB Connection success")
	return client
}

func SetCollection(c *mongo.Collection){
	collection = c
}


func insertOneMovie(movie model.Netflix){
	inserted,err := collection.InsertOne(context.Background(),movie)

	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("Inserted 1 movie ",inserted.InsertedID)
}

func updateOneMovie(movieID string){
	id,_ := bson.ObjectIDFromHex(movieID)
	filter := bson.M{"_id":id}
	update := bson.M{"$set":bson.M{"watched":true}}

	result,err := collection.UpdateOne(context.Background(),filter,update)

	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("modifiedCount: ",result.ModifiedCount)
}

func deleteOneMovie(movieID string){
	id,_ := bson.ObjectIDFromHex(movieID);

	filter := bson.M{"_id":id}

	result,err := collection.DeleteOne(context.Background(),filter)

	if err != nil{
		log.Fatal(err)
	}

	fmt.Println("",result)
}


func deleteAllMovie(){
	deletedResult,err := collection.DeleteMany(context.Background(),bson.M{})
	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("deleted Count is ",deletedResult.DeletedCount)
}

func getAllMovies() []bson.M{
	cursor,err := collection.Find(context.Background(),bson.M{})
	if err != nil{
		log.Fatal(err)
	}
	var movies []bson.M;
	for cursor.Next(context.Background()){
		var movie bson.M;
		err := cursor.Decode(&movie)
		if err != nil{
			log.Fatal(err)
		}
		movies = append(movies, movie)
	}

	defer cursor.Close(context.Background())

	return movies;

}

//Actual Controller

func GetMyAllMovies(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	allMovies := getAllMovies()
	json.NewEncoder(w).Encode(allMovies)
}

func CrteateMovie(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","appication/json")
	var movie model.Netflix
	json.NewDecoder(r.Body).Decode(&movie)
	insertOneMovie(movie)
	json.NewEncoder(w).Encode(movie)
}

func MarkWatched(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","appication/json")

	movieId := chi.URLParam(r,"id")
	updateOneMovie(movieId)
	json.NewEncoder(w).Encode(movieId)
}

func DeleteOneMovie(w http.ResponseWriter,r * http.Request){
	w.Header().Set("Content-Type","appication/json")
	movieId := chi.URLParam(r,"id")
	deleteOneMovie(movieId)
	json.NewEncoder(w).Encode("Hey required Movie is deleted.")
}

func DeleteAllMovie(w http.ResponseWriter,r * http.Request){
	w.Header().Set("Content-Type","appication/json")
	deleteAllMovie()
	json.NewEncoder(w).Encode("All Movies are deleted.")
}