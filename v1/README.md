
````markdown
# Go CRUD REST API

A simple **CRUD REST API** built with **Go (Golang)** using only the **standard library** — no frameworks required.  
This API allows you to **create, read, update, and delete users** in memory.

---

## 🔹 Features
- ✅ Create new users with a **unique ID**
- ✅ Get all users or a single user by ID
- ✅ Update user details (Name, Email, Age)
- ✅ Delete users
- ✅ In-memory storage (no database required)
- ✅ Beginner-friendly and easy to understand

---

## 🔹 Installation & Running

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/go-crud-api.git
cd go-crud-api
````

2. **Install dependencies**

```bash
go mod tidy
```

3. **Run the server**

```bash
go run main.go
```

The server will start on **[http://localhost:8000](http://localhost:8000)**

---

## 🔹 API Endpoints

### 1. Get All Users

```http
GET /users
```

### 2. Create a New User

```http
POST /users
Content-Type: application/json
```

Body:

```json
{
  "name": "Imran",
  "email": "imran@example.com",
  "age": 25
}
```

### 3. Get a Single User

```http
GET /users/{id}
```

### 4. Update a User

```http
PUT /users/{id}
Content-Type: application/json
```

Body:

```json
{
  "name": "Updated Name",
  "email": "updated@example.com",
  "age": 30
}
```

### 5. Delete a User

```http
DELETE /users/{id}
```

---
