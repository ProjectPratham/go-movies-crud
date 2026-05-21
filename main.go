package main

import (
	"fmt"
	"log"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"github.com/gorilla/mux"
)

// Struct and Slices -> our DB
type Movie struct{
	ID string `json:"id"` // using json as it sends "ID" : "4" as "id" : "4" 
	Isbn string `json:"isbn"` // we define stuff in caps as lowercase scope is private while uppercase scope is public 
	Title string `json:"title"` // hence we can export this to other files if in uppercase
	Director *Director `json:"director"` // pointer used incase its nil and for memory efficiency
}
type Director struct{
	Firstname string `json:"firstname"`
	Lastname string `json:"lastname"`
}

var movies []Movie
func getMovies(w http.ResponseWriter, r *http.Request ){
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(movies)
}

func deleteMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	for index, item := range movies {
		if item.ID == params["id"]{
			movies = append(movies[:index],movies[index+1:]...) // ... at end expands movies[index+1:] in individual elements
			break 
		}
	}
	json.NewEncoder(w).Encode(movies)
}
func getMovie (w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	for _,item := range movies {
		if item.ID == params["id"]{
			json.NewEncoder(w).Encode(item)
			break
		}
	}
}
func createMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	movie.ID=strconv.Itoa(rand.Intn(100000000))
	movies=append(movies, movie)
	json.NewEncoder(w).Encode(movie)
}
func updateMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	for index,item := range movies {
		if params["id"]==item.ID{
			movies[index]=movie
			movies[index].ID=params["id"]
			break
		}
	}
	json.NewEncoder(w).Encode(movies)
}
func main(){
	r := mux.NewRouter()
	movies = append(movies, Movie{ID: "1", Isbn:"438227", Title: "Movie One", Director: &Director{Firstname: "John", Lastname: "Doe"}}) 
	movies = append(movies, Movie{ID:"2", Isbn: "45455", Title: "Movie Two", Director: &Director{Firstname: "Steve", Lastname: "Smith"}})
	r.HandleFunc("/movies",getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}",getMovie).Methods("GET")
	r.HandleFunc("/movies",createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}",updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}",deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at 8000")
	log.Fatal(http.ListenAndServe(":8000",r))
}