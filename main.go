package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Movie struct {
	Id int
	Title string
	Description string
	Rating string
}

type UpdateMovieInput struct {
	Title 				*string
	Description 	*string
	Rating 				*string
}


var movieData = []Movie{
	{
        Id:          1,
        Title:       "The Dark Knight",
        Description: "Batman fights the Joker",
        Rating:      "9.0",
    },
    {
        Id:          2,
        Title:       "Inception",
        Description: "Dream within a dream",
        Rating:      "8.8",
    },
}

func rootHandler(w http.ResponseWriter, r *http.Request ){
	if r.URL.Path != "/" {
		fmt.Fprintf(w,"No Routes Found %d", http.StatusNotFound)
		return 
	}
	if r.Method != "GET" {
		fmt.Fprintf(w,"Wrong Method %d", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w,"Welcome to the Movie Page")
}

func getMoviesHandler(w http.ResponseWriter, r *http.Request){
	
	if r.URL.Path != "/movies" {
		fmt.Fprintf(w,"Routes not found %d",http.StatusNotFound)
	}

	if r.Method != "GET" {
		fmt.Fprintf(w,"Wrong Method %d",http.StatusMethodNotAllowed)
	}

	w.Header().Set("Content-Type","application/json")

	json.NewEncoder(w).Encode(movieData)
}

func getMovieHandler(w http.ResponseWriter , r *http.Request){

	path := r.URL.Path

	if r.Method != "GET" {
		http.Error(w,"Wrong Method",http.StatusMethodNotAllowed)
	}


	idStr := strings.TrimPrefix(path,"/movies/")
	id , err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w,"Invalid Movie ID",http.StatusBadRequest)
		return 
	}

	for _, movie := range movieData {
		if movie.Id == id {
			w.Header().Set("Content-Type","application/json")
			json.NewEncoder(w).Encode(movie)
			return 
		}
	}
}

func createMovieHandler(w http.ResponseWriter, r *http.Request){

	if r.URL.Path != "/movies" {
		http.Error(w,"Invalid Route",http.StatusNotFound)
	}

	if r.Method != "POST" {
		http.Error(w,"Invalid Method",http.StatusMethodNotAllowed)
	}

	var newMovie Movie

	if err := json.NewDecoder(r.Body).Decode(&newMovie); err != nil {
		http.Error(w,"Invalid Json Data",http.StatusBadRequest)
		return
	}

	newMovie.Id = len(movieData) + 1
	movieData = append(movieData, newMovie)


	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newMovie)
	
}

func updateMovieHandler(w http.ResponseWriter, r *http.Request){

	if r.Method != "PATCH" {
		http.Error(w,"Invalid Method",http.StatusMethodNotAllowed)
		return 
	}

	path := r.URL.Path
	idStr := strings.TrimPrefix(path,"/movies/")
	id , err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w,"Invalid Id",http.StatusBadRequest)
		return 
	}

	var input UpdateMovieInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w,"Invalid JSON",http.StatusBadRequest)
		return 
	}

	for i := range movieData {
		if movieData[i].Id == id {
			if input.Title != nil {
				movieData[i].Title = *input.Title
			}
			if input.Description != nil {
				movieData[i].Description = *input.Description
			}
			if input.Rating !=nil {
				movieData[i].Rating = *input.Rating
			}

			w.Header().Set("Content-Type","application/json")
			json.NewEncoder(w).Encode(movieData[i])
			return
		}	
	}
	http.Error(w,"Movie not Found",http.StatusNotFound)
}

func deleteMovieHandler(w http.ResponseWriter, r *http.Request){

	if r.Method != http.MethodDelete {
		http.Error(w,"Invalid Method",http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	idStr := strings.TrimPrefix(path,"/movies/")
	id,err := strconv.Atoi(idStr);
	if err != nil {
		http.Error(w,"Invalid Json",http.StatusBadRequest)
		return 
	}

	for i := range movieData{
		if movieData[i].Id == id {
			movieData = append(movieData[:i],movieData[i+1:]...)
			w.Header().Set("Content-Type","application/json")
			w.WriteHeader(http.StatusOK)
			response := map[string]any{
				"status":true,
				"message":"Data Deleted",
			}
			json.NewEncoder(w).Encode(response)
			return 
		}
	}


}


func movieHandler(w http.ResponseWriter, r *http.Request){
	switch r.Method {
		case http.MethodGet:
			getMoviesHandler(w,r)
		case http.MethodPost:
			createMovieHandler(w,r)
		default:
			w.Header().Set("Allow","GET,POST")
			http.Error(w,"Method not allowed",http.StatusMethodNotAllowed)
	}
}

func movieIdHandler(w http.ResponseWriter, r *http.Request){
	switch r.Method {
		case http.MethodGet:
			getMovieHandler(w,r)
		case http.MethodPatch:
			updateMovieHandler(w,r)
		case http.MethodDelete:
			deleteMovieHandler(w,r)
		default:
			http.Error(w,"Invalid method",http.StatusMethodNotAllowed)
	}
}


func main() {
	http.HandleFunc("/",rootHandler)
	http.HandleFunc("/movies",movieHandler)
	http.HandleFunc("/movies/",movieIdHandler)


	fmt.Println("Server is running on :8080")
	if err := http.ListenAndServe(":8080",nil); err != nil {
		log.Fatal(err)
	}

}