package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"time"

	"github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)


// ---------------------------
// User struct
// Represents a single user in memory
// ---------------------------
type User struct {
	IDValue  int    // internal integer ID
	NameVal  string // user's name
	EmailVal string // user's email
}

// GraphQL methods for User
func (u *User) ID() graphql.ID {
	// Return ID as graphql.ID (string)
	return graphql.ID(fmt.Sprintf("%d", u.IDValue))
}

func (u *User) Name() string {
	return u.NameVal
}

func (u *User) Email() string {
	return u.EmailVal
}


// ---------------------------
// Message struct
// Represents a message returned by mutation
// ---------------------------
type Message struct {
	MessageVal   string // content of the message
	TimestampVal string // timestamp of sending
}

// GraphQL methods for Message
func (m *Message) Message() string {
	return m.MessageVal
}

func (m *Message) Timestamp() string {
	return m.TimestampVal
}


// ---------------------------
// In-memory database
// List of sample users for demo purposes
// ---------------------------
var USERS = []*User{
	{IDValue: 1, NameVal: "Alice", EmailVal: "alice@example.com"},
	{IDValue: 2, NameVal: "Bob", EmailVal: "bob@example.com"},
	{IDValue: 3, NameVal: "Carol", EmailVal: "carol@example.com"},
}


// ---------------------------
// Resolver
// Implements all GraphQL resolvers (queries & mutations)
// ---------------------------
type Resolver struct{}

// Simple hello query
func (r *Resolver) Hello() string {
	return "Hello from GraphQL!"
}

// Returns all users
func (r *Resolver) Users() []*User {
	return USERS
}

// Returns a single user by ID
func (r *Resolver) User(args struct{ ID string }) *User {
	for _, u := range USERS {
		if fmt.Sprintf("%d", u.IDValue) == args.ID {
			return u
		}
	}
	return nil
}

// Sends a message (mutation) and returns a Message struct
func (r *Resolver) SendMessage(args struct{ Message string }) *Message {
	return &Message{
		MessageVal:   args.Message,
		TimestampVal: time.Now().Format(time.RFC3339), // ISO8601 timestamp
	}
}


// ---------------------------
// Main function
// ---------------------------
func main() {
	// Load GraphQL schema from file
	schemaBytes, err := os.ReadFile("schema.graphql")
	if err != nil {
		panic(err)
	}

	// Parse schema and attach resolvers
	schema := graphql.MustParseSchema(string(schemaBytes), &Resolver{})

	// Load HTML template for GraphiQL UI
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	// Root route serves GraphiQL UI
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Execute template with nil data (can be extended)
		tmpl.Execute(w, nil)
	})

	// GraphQL endpoint
	http.Handle("/graphql", &relay.Handler{Schema: schema})

	// Inform server is running
	fmt.Println("Server running at http://localhost:8080")

	// Start HTTP server
	http.ListenAndServe(":8080", nil)
}
