package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// model
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// in - memory stroge
var users = make(map[string]User)

// Response Handler

func responseWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// User create handler
func createUser(w http.ResponseWriter, r *http.Request) {
	var user User
	// create decoder
	decoder := json.NewDecoder(r.Body)
	// store json data into user
	err := decoder.Decode(&user)

	if err != nil {
		responseWithJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid Request",
		})
		return
	}

	user.ID = uuid.New().String()
	users[user.ID] = user
	responseWithJSON(w, http.StatusOK, user)

}
// get userList handler
func getUsers(w http.ResponseWriter, _ *http.Request) {
	userList := []User{}

	for _, user := range users {
		userList = append(userList, user)
	}
	responseWithJSON(w, http.StatusOK, userList)
}

// found user by id
func getUserByID(w http.ResponseWriter, r *http.Request) (User, bool) {
	urlPath := r.URL.Path
	parts := strings.Split(urlPath, "/")
	id := parts[len(parts)-1]

	user, exists := users[id]
	if !exists {
		responseWithJSON(w, http.StatusNotFound, map[string]string{
			"error": "User not found!",
		})
		return User{}, false
	}
	return user, true
}

// get user 
func getUser(w http.ResponseWriter, r *http.Request) {
	user, ok := getUserByID(w, r)
	if !ok {
		return
	}
	responseWithJSON(w, http.StatusOK, user)
}

// update user
func updateUser(w http.ResponseWriter, r *http.Request) {
	user, ok := getUserByID(w, r)
	if !ok {
		return
	}

	var updatedData User
	err := json.NewDecoder(r.Body).Decode(&updatedData)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user.Name = updatedData.Name
	user.Email = updatedData.Email
	user.Age = updatedData.Age

	users[user.ID] = user

	responseWithJSON(w, http.StatusOK, user)
}

// delete usere
func deleteUser(w http.ResponseWriter, r *http.Request) {
	user, ok := getUserByID(w, r)
	if !ok {
		return
	}

	delete(users, user.ID)
	responseWithJSON(w, http.StatusOK, map[string]string{"message": "User deleted"})
}

func main() {
	// /users endpoint
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getUsers(w, r)
		} else if r.Method == http.MethodPost {
			createUser(w, r)
		} else {
			responseWithJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Invalid route"})
		}

	})

	// /users/id endpoint
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getUser(w, r)
		case http.MethodPut:
			updateUser(w, r)
		case http.MethodDelete:
			deleteUser(w, r)
		default:
			responseWithJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		}

	})

	fmt.Println("Server running on port 8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
