# Match Me

A full-stack social matching application built with Go, GraphQL, REST API, PostgreSQL, Docker, and React.

Users can:
- Register and log in
- Create profiles and bios
- Set matching preferences
- Receive user recommendations
- Send and accept connection requests
- Chat in real time using GraphQL subscriptions

---

# Tech Stack

## Backend
- Go
- gqlgen
- GraphQL
- REST API
- PostgreSQL
- Gorilla WebSocket
- Django on python admin panel
- JWT Authentication

## Frontend
- React
- Vite
- TypeScript

## DevOps
- Docker
- Docker Compose

---

# Project Architecture

- **Chat system** uses **GraphQL Queries + Subscriptions**
- Everything else runs on a **RESTful API**

---

# Getting Started

## Run the Project

Open or download docker and put a terminal command in root folder: 

```bash
docker compose up --build
```

After the containers start, open the frontend:

```txt
http://localhost:5173/login
```

---

# Accessing GraphQL Playground

1. Stop the backend Docker container
2. Run the backend manually in the backend folder

```bash
cd backend
go run ./cmd/dev
```

Then open:

```txt
http://localhost:8080/
```

---

# GraphQL Authentication

## Register

```graphql
mutation {
  register(
    email: "test@test.com"
    password: "123456"
  ) {
    id
    token
  }
}
```

Save the returned token.

---

## Login

```graphql
mutation {
  login(
    email: "test@test.com"
    password: "123456"
  ) {
    id
    token
  }
}
```

---

# Authorization Header

Open the **Headers** section in GraphQL Playground and add:

```json
{
  "Authorization": "Bearer YOUR_TOKEN"
}
```

Replace `YOUR_TOKEN` with your JWT token.

---

# GraphQL Query Examples

## Update Profile

```graphql
mutation {
  updateMyProfile(
    input: {
      displayName: "Alex"
      aboutMe: "Coffee and music"
      city: "Helsinki"
    }
  ) {
    userId
    displayName
    city
  }
}
```

---

## Update Bio

```graphql
mutation {
  updateMyBio(
    input: {
      music: "rock"
      food: "pizza"
      hobbies: "gaming"
      personality: "introvert"
      gender: "male"
      age: 25
    }
  ) {
    music
    hobbies
    age
  }
}
```

---

## Update Preferences

```graphql
mutation {
  updateMyPreferences(
    input: {
      preferredMusic: "rock"
      preferredFood: "pizza"
      preferredHobbies: "gaming"
      preferredGender: "female"
      maxDistanceKM: 100
    }
  )
}
```

---

## Get Recommendations

```graphql
query {
  recommendations {
    id
    name
    online

    bio {
      music
      hobbies
      age
    }

    profile {
      displayName
      city
      aboutMe
    }
  }
}
```

---

## Send Connection Request

```graphql
mutation {
  sendConnectionRequest(id: "2")
}
```

---

## Accept Connection Request

```graphql
mutation {
  acceptConnectionRequest(id: "2")
}
```
