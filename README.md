# Simple API for a Task Management System
A simple **RESTful API** for managing tasks, built with **Golang (Gin + GORM)** and **PostgreSQL**.  
The API supports **CRUD operations**, validation, and filtering with features like **pagination** and **search**.  
Everything runs in **Docker** using `docker-compose`.

---

## 📌 Features

### Task model
- `id`, `title`, `description`, `status` (`pending` or `completed`)
- `due_date`, `created_at`, `updated_at`
- `title` is **required** and **unique**
- `status` defaults to **pending**
- `due_date` must be a **future date**

### CRUD endpoints
- Create
- Get All
- Get by ID
- Update
- Delete

### Filtering
- By `status`
- By `due_date` (`YYYY-MM-DD`)
- Search by `title`

### Extras
- Pagination (`?page=1&limit=10`)
- PostgreSQL storage with migrations
- Fully containerized with Docker Compose

---

## Setup Instructions
The proceeding instructions assume you have Docker installed on your local computer.

### 1. Clone the repository
```bash
git clone https://github.com/JoshuaNgugi/task-api.git
cd task-api
```

### 2. Set up environment variables
Create a .env file in the project root (use the .env.example for reference):
```bash
DB_USER=<replace-with-db-user>
DB_PORT=<replace-with-db-port>
DB_PASSWORD=<replace-with-db-password>
DB_NAME=<replace-with-db-name>
```

### 3. Run the services
```bash
docker-compose up --build
```
This will start:

Golang API (on http://localhost:8080)
PostgreSQL database (on the set port)