package main

import (
	// "context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/graphql-go/graphql"
)

var (
    // admin credentials
    adminUsername = "admin"
    adminPassword = "admin123"
)

var (
	// user data storage
	users = make(map[string]string)

	userType = graphql.NewObject(graphql.ObjectConfig{
		Name: "User",
		Fields: graphql.Fields{
			"username": &graphql.Field{
				Type: graphql.String,
			},
			"password": &graphql.Field{
				Type: graphql.String,
			},
		},
	})

	rootQuery = graphql.NewObject(graphql.ObjectConfig{
		Name: "RootQuery",
		Fields: graphql.Fields{
			"user": &graphql.Field{
				Type: userType,
				Args: graphql.FieldConfigArgument{
					"username": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"password": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					username, _ := p.Args["username"].(string)
					password, _ := p.Args["password"].(string)

					// Simulated user authentication
					hashedPassword, ok := users[username]
					if ok && password == hashedPassword {
						return map[string]interface{}{
							"username": username,
							"password": hashedPassword,
						}, nil
					}

					return nil, nil
				},
			},
		},
	})

	schema, _ = graphql.NewSchema(graphql.SchemaConfig{
		Query: rootQuery,
	})
)

func init() {
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/{page}", pageHandler).Methods("GET")
	r.HandleFunc("/graphql", graphqlHandler).Methods("POST")
	r.HandleFunc("/login", loginHandler).Methods("POST")
	r.HandleFunc("/signup", signupHandler).Methods("POST")
	r.HandleFunc("/forgot", forgotHandler).Methods("POST")
	r.HandleFunc("/admin", adminHandler).Methods("GET")
	http.Handle("/", r)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	err := template.Must(template.ParseFiles("template/signup.html")).Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	page := vars["page"]

	err := template.Must(template.ParseFiles("template/" + page + ".html")).Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func graphqlHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusBadRequest)
		return
	}

	var params map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := params["query"].(string)

	// ctx := context.Background()
	result := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: query,
		// Context:       ctx,
	})

	if len(result.Errors) > 0 {
		for _, err := range result.Errors {
			fmt.Println(err)
		}
	}

	json.NewEncoder(w).Encode(result)
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
    // Display list of username and password

    fmt.Fprintf(w, "<h1>Stored User List</h1>")
    fmt.Fprintf(w, "<p>Here are the stored usernames and passwords:</p>")

    if len(users) == 0 {
        fmt.Fprintf(w, "<p>No users have been stored yet.</p>")
    } else {
        fmt.Fprintf(w, "<ul>")
        for username, password := range users {
            fmt.Fprintf(w, "<li>Username: %s, Password: %s</li>", username, password)
        }
        fmt.Fprintf(w, "</ul>")
    }
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	loginQuery := fmt.Sprintf(`
        query {
            user(username: "%s", password: "%s") {
                username
            }
        }
    `, username, password)

	params := graphql.Params{Schema: schema, RequestString: loginQuery}
	result := graphql.Do(params)

	if len(result.Errors) == 0 && result.Data != nil {
		user := result.Data.(map[string]interface{})["user"]
		if user != nil {
			http.Redirect(w, r, "/AboutUs", http.StatusSeeOther)
			return
		}
	}

	fmt.Fprintf(w, "Invalid Credentials!")
}

func signupHandler(w http.ResponseWriter, r *http.Request) {

	err := template.Must(template.ParseFiles("template/signup.html")).Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	newUsername := r.FormValue("newUsername")
	newPassword := r.FormValue("newPassword")

	// Check if the username is already taken
	if _, exists := users[newUsername]; exists {
		fmt.Fprintf(w, "Username already exists. Please choose another username.")
		return
	}

	// Simulated user registration with plain text password
	users[newUsername] = newPassword

	fmt.Fprintf(w, "Account created successfully.")
}

func forgotHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusBadRequest)
	}
	email := r.FormValue("email")
	if email == "email" {
		fmt.Fprintf(w, "Your Password has been reset.")
	} else {
		fmt.Fprintf(w, "EMAIL NOT FOUND")
	}
}

func main() {
	http.ListenAndServe(":1111", nil)
}
