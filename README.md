# Go GraphQL Server

![Go](https://img.shields.io/badge/go-1.25-blue)
![GraphQL](https://img.shields.io/badge/graphql--go-1.5.0-lightgrey)
![Relay](https://img.shields.io/badge/graphql--go%2Frelay-1.5.0-yellow)
![HTTP](https://img.shields.io/badge/router--net%2Fhttp-latest-blue)
![Render](https://img.shields.io/badge/render-deployed-brightgreen)

Simple GraphQL server written in Go using **graph-gophers/graphql-go** with queries, mutations, and an interactive GraphiQL UI.

---

## Run Locally

1. Install dependencies:

```
go mod tidy
```

2. Run the server:

```
go run .
```

3. Open GraphiQL:

[http://localhost:8080/](http://localhost:8080/)

---

## Endpoints

| Path       | Method | Description                      |
|------------|--------|----------------------------------|
| `/graphql` | POST   | Main GraphQL endpoint            |
| `/`        | GET    | GraphiQL UI for interactive use  |

---

## GraphQL Queries (Examples)

### 1. Hello query

```
{
  hello
}
```

### 2. Get all users

```
{
  users {
    id
    name
    email
  }
}
```

### 3. Get a single user by ID

```
{
  user(id: "2") {
    id
    name
    email
  }
}
```

---

## GraphQL Mutation

### Send a message

```
mutation {
  sendMessage(message: "Hello world!") {
    message
    timestamp
  }
}
```

---

## Curl Examples

### Query Hello

``` 
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"{ hello }\"}"
```

### Query All Users

``` 
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"{ users { id name email } }\"}"
```

### Query Single User

``` 
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"{ user(id: \\\"2\\\") { id name email } }\"}"
```

### Mutation: Send Message

``` 
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation { sendMessage(message: \\\"Hello from curl\\\") { message timestamp } }\"}"
```

---

## Features

- **GraphQL Queries**: `hello`, `users`, `user(id: ID)`  
- **GraphQL Mutation**: `sendMessage(message: String)`  
- **Interactive GraphiQL UI** at `/`  
- Runs on **net/http** (dev)  
- Fully deployable on **Render.com**

---

## Technology Stack

- **Go 1.25** – compiled, statically typed language  
- **github.com/graph-gophers/graphql-go v1.5.0** – GraphQL implementation for Go  
- **graphql-go/relay** – helper for GraphQL HTTP handling  
- **net/http** – standard HTTP server/router  
- **Render.com** – zero-config deployment

---

## go.mod (Excerpt)

```
# Specifies the Go module name and required dependencies
module go-graphql-server

# Go language version used
go 1.25

# Required external dependencies with versions
require github.com/graph-gophers/graphql-go v1.5.0
```

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
