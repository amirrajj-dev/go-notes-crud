# 📝 Go Notes CRUD

A full-stack notes application with JWT authentication, featuring a Go/Gin backend and a React/TanStack Query frontend. This project demonstrates a clean architecture approach with separation of concerns, complete CRUD operations, and Swagger documentation.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![React Version](https://img.shields.io/badge/React-18.2+-61DAFB?style=flat&logo=react)
![License](https://img.shields.io/badge/License-MIT-green)

## 🚀 Live Demo Screenshots

| Home Page | Add Note | Update Note | Delete Note |
|-----------|----------|-------------|-------------|
| ![Home](./frontend/public/screenshots/home.png) | ![Add](./frontend/public/screenshots/home-add-note.png) | ![Update](./frontend/public/screenshots/home-update-note.png) | ![Delete](./frontend/public/screenshots/home-delete-note.png) |

## ✨ Features

- 🔐 **JWT Authentication** - Secure user registration and login
- 📝 **Full CRUD Operations** - Create, Read, Update, and Delete notes
- 🎨 **Modern UI** - Built with Tailwind CSS and Framer Motion animations
- 📱 **Responsive Design** - Works seamlessly on desktop and mobile devices
- 📚 **Swagger Documentation** - Interactive API documentation
- 🗄️ **MongoDB Database** - NoSQL database for flexible data storage
- ⚡ **TanStack Query** - Efficient server-state management in React
- 🛡️ **Type Safety** - TypeScript on frontend, strong Go types on backend

## 🛠️ Tech Stack

### Backend
![Go](https://skillicons.dev/icons?i=go)
![MongoDB](https://skillicons.dev/icons?i=mongodb)
![Docker](https://skillicons.dev/icons?i=docker)

| Technology | Purpose |
|------------|---------|
| **Go 1.21+** | Core backend language |
| **Gin** | Web framework for routing and middleware |
| **MongoDB** | Database for storing users and notes |
| **Docker** | Containerization for MongoDB and Mongo Express |
| **Swagger** | API documentation |
| **JWT** | Authentication and authorization |

### Frontend
![React](https://skillicons.dev/icons?i=react)
![TypeScript](https://skillicons.dev/icons?i=typescript)
![Tailwind](https://skillicons.dev/icons?i=tailwind)
![Vite](https://skillicons.dev/icons?i=vite)

| Technology | Purpose |
|------------|---------|
| **React 18** | UI library |
| **TypeScript** | Type safety |
| **TanStack Query** | Server state management |
| **Axios** | HTTP client |
| **Tailwind CSS** | Styling with DaisyUI components |
| **Framer Motion** | Animations |
| **Vite** | Build tool |
| **React Router** | Client-side routing |
| **Sonner** | Toast notifications |

## 📁 Project Structure

```
go-notes-crud/
├── backend/
│ ├── cmd/
│ │ └── api/
│ │ └── main.go # Application entry point
│ ├── internal/
│ │ ├── app/
│ │ │ └── app.go # Application bootstrap
│ │ ├── configs/
│ │ │ └── configs.go # Configuration management
│ │ ├── db/
│ │ │ └── db.go # MongoDB connection
│ │ ├── handlers/
│ │ │ ├── note.handler.go # Note HTTP handlers
│ │ │ └── user.handler.go # Auth HTTP handlers
│ │ ├── helpers/
│ │ │ └── bind-json.helper.go # JSON binding helper
│ │ ├── middlewares/
│ │ │ ├── auth.middleware.go # JWT authentication
│ │ │ └── cors.middleware.go # CORS configuration
│ │ ├── models/
│ │ │ ├── note.model.go # Note data model
│ │ │ └── user.model.go # User data model
│ │ ├── repository/
│ │ │ ├── repository.go # Repository interface
│ │ │ ├── note.repository.go # Note DB operations
│ │ │ └── user.repository.go # User DB operations
│ │ ├── routes/
│ │ │ ├── note.routes.go # Note routes
│ │ │ └── user.routes.go # Auth routes
│ │ ├── server/
│ │ │ └── server.go # Gin server setup
│ │ ├── services/
│ │ │ ├── auth.service.go # Authentication logic
│ │ │ └── note.service.go # Note business logic
│ │ └── utils/
│ │ ├── api-response.util.go
│ │ ├── extract-from-context.util.go
│ │ ├── password-helper.util.go
│ │ └── user-response.util.go
│ ├── docs/
│ │ ├── docs.go
│ │ ├── swagger.json
│ │ └── swagger.yaml
│ ├── docker-compose.yml
│ ├── go.mod
│ └── go.sum
│
└── frontend/
├── src/
│ ├── api/
│ │ └── api.helper.ts # API endpoints
│ ├── hooks/
│ │ ├── mutations/ # TanStack mutations
│ │ │ ├── create-note.ts
│ │ │ ├── delete-note.ts
│ │ │ ├── login.ts
│ │ │ ├── register.ts
│ │ │ └── update-note.ts
│ │ └── queries/ # TanStack queries
│ │ ├── notes.ts
│ │ ├── note.ts
│ │ └── user.ts
│ ├── pages/
│ │ ├── home/
│ │ │ ├── Home.tsx
│ │ │ └── ui/
│ │ │ ├── CreateNoteSection.tsx
│ │ │ ├── DeleteConfirmationModal.tsx
│ │ │ └── NoteItem.tsx
│ │ ├── signin/
│ │ │ └── SignIn.tsx
│ │ └── signup/
│ │ ├── Signup.tsx
│ │ └── ui/
│ ├── providers/
│ │ └── tanstack-provider.tsx
│ ├── types/
│ │ ├── api.type.ts
│ │ ├── note.type.ts
│ │ └── user.type.ts
│ └── utils/
│ ├── queryClient.ts
│ └── queryConfig.ts
├── package.json
├── vite.config.ts
├── tsconfig.json
└── index.html
```


## 🔗 API Endpoints

### Health Check
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/health` | Health check endpoint |

### Authentication
| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| `POST` | `/api/auth/register` | Register a new user | ❌ |
| `POST` | `/api/auth/login` | Login user | ❌ |
| `GET` | `/api/auth/me` | Get current user info | ✅ |

### Notes (All require JWT)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/notes` | Create a new note |
| `GET` | `/api/notes` | Get all user notes |
| `GET` | `/api/notes/:id` | Get a specific note |
| `PUT` | `/api/notes/:id` | Update a note |
| `DELETE` | `/api/notes/:id` | Delete a note |

### Documentation
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/swagger/*any` | Interactive Swagger UI |

## 🚀 Getting Started

### Prerequisites

![Go](https://skillicons.dev/icons?i=go)
![Node](https://skillicons.dev/icons?i=nodejs)
![Docker](https://skillicons.dev/icons?i=docker)

- Go 1.21 or higher
- Node.js 18+ and Bun/npm
- Docker and Docker Compose (for MongoDB)

### Backend Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/amirrajj-dev/go-notes-crud.git
   cd go-notes-crud/backend
   ```

2. **Start MongoDB with Docker Compose**
   ```
   docker-compose up -d
   ```
   This starts:

   - MongoDB on `localhost:27017`
   - Mongo Express (DB GUI) on `http://localhost:8081`

3. **Set up environment variables**

   Create a `.env` file in the backend directory:

   ```env
   PORT=:3000
   DB_URI=mongodb://admin:password123@localhost:27017/
   DB_NAME=notes_db
   JWT_SECRET=your-secret-key-here
   ENVIRONMENT=development
   ```

4. **Run the backend**

   ```bash
   go mod download
   go run cmd/api/main.go
   ```
   Server will start on http://localhost:3000


## Frontend Setup

1. Navigate to frontend directory

   ```bash
   cd ../frontend
   ```

2. **Install dependencies**

   ```bash
   bun install
   ```

3. **Set up environment variables**

   Create a .env file in the frontend directory:
   ```env
   VITE_BACKEND_URL=http://localhost:3000/api
   ```

4. **Run the development server**

   ```
   bun run dev
   ```
   
   Frontend will start on http://localhost:5173


## 🔐 Authentication Flow

1. User registers with email/username/password
2. Password is hashed using bcrypt before storage
3. User logs in with credentials
4. Server validates and returns a JWT token
5. Token is stored in localStorage on frontend
6. Subsequent requests include token in `Authorization: Bearer <token>` header
7. Auth middleware validates token and extracts user ID
8. Notes are filtered by user ID (users can only see their own notes)


## 🎨 Frontend Features

- **Authentication Pages**: Sign up and Sign in with form validation
- **Notes Dashboard**: View all notes in a responsive grid layout
- **Create Note**: Modal/form for adding new notes
- **Update Note**: Inline editing or modal-based update
- **Delete Note**: Confirmation modal before deletion
- **Loading States**: Skeleton loaders and spinners
- **Toast Notifications**: Success/error feedback using Sonner
- **Animations**: Smooth page transitions with Framer Motion

## 📦 Production Build

**Backend**

```bash
cd backend
go build -o bin/api cmd/api/main.go
./bin/api
```

**Frontend**

```bash
cd frontend
bun run build
# Output will be in the 'dist' folder
```


## ⭐ Show Your Support

If you found this project helpful, please give it a ⭐ on GitHub!