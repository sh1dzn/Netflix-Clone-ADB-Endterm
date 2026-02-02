# Netflix Clone - Advanced Database (NoSQL) Final Project

A full-stack web application built with React, Vite, Go, and MongoDB, featuring a Netflix-style streaming platform with comprehensive movie management, user authentication, reviews, watchlist, watch history, and analytics.

## 📊 Project Overview

This project is a Netflix clone that demonstrates advanced MongoDB features including:
- Multiple collections with embedded and referenced documents
- Complex aggregation pipelines
- Advanced CRUD operations with MongoDB operators
- Compound indexes for query optimization
- User authentication and authorization
- RESTful API design with Go

## 🏗️ System Architecture

```
┌─────────────────┐         ┌─────────────────┐         ┌─────────────────┐
│   React + Vite  │ ◄─────► │   Go Backend    │ ◄─────► │    MongoDB      │
│    Frontend     │  HTTP   │   REST API      │  Driver │    Database     │
└─────────────────┘         └─────────────────┘         └─────────────────┘
```

### Technology Stack

**Frontend:**
- React 18
- Vite (build tool)
- React Router (navigation)
- Axios (HTTP client)
- CSS3 (styling)

**Backend:**
- Go 1.21
- Gorilla Mux (routing)
- MongoDB Go Driver
- JWT (authentication)
- bcrypt (password hashing)

**Database:**
- MongoDB (NoSQL database)

## 📁 Project Structure

```
.
├── backend/
│   ├── config/
│   │   └── database.go           # MongoDB connection & indexes
│   ├── handlers/
│   │   ├── auth.go               # Authentication endpoints
│   │   ├── movies.go             # Movies CRUD endpoints
│   │   ├── reviews.go            # Reviews endpoints
│   │   ├── watchlist.go          # Watchlist endpoints
│   │   ├── history.go            # Watch history endpoints
│   │   └── analytics.go          # Aggregation endpoints
│   ├── middleware/
│   │   └── auth.go               # JWT authentication middleware
│   ├── models/
│   │   ├── user.go               # User model
│   │   ├── movie.go              # Movie model
│   │   ├── review.go             # Review model
│   │   ├── watchlist.go          # Watchlist model
│   │   └── history.go            # Watch history model
│   ├── utils/
│   │   ├── jwt.go                # JWT utilities
│   │   └── response.go           # Response helpers
│   ├── scripts/
│   │   └── seed.go               # Database seeder
│   ├── go.mod
│   └── main.go                   # Application entry point
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── Navbar.jsx
│   │   │   └── Navbar.css
│   │   ├── context/
│   │   │   └── AuthContext.jsx   # Authentication context
│   │   ├── pages/
│   │   │   ├── Login.jsx         # Login page
│   │   │   ├── Register.jsx      # Registration page
│   │   │   ├── Home.jsx          # Browse movies page
│   │   │   ├── MovieDetail.jsx   # Movie details page
│   │   │   ├── Watchlist.jsx     # User watchlist
│   │   │   ├── History.jsx       # Watch history
│   │   │   └── Analytics.jsx     # Analytics dashboard
│   │   ├── services/
│   │   │   └── api.js            # API service layer
│   │   ├── App.jsx               # Main app component
│   │   ├── main.jsx              # Entry point
│   │   └── index.css             # Global styles
│   ├── package.json
│   ├── vite.config.js
│   └── index.html
├── netflix_titles.csv            # Netflix dataset
├── .env                          # Environment variables
├── README.md                     # This file
└── REPORT.md                     # Detailed project report
```

## 🗄️ Database Schema

### Collections

#### 1. users
```javascript
{
  _id: ObjectId,
  email: String (unique),
  password: String (hashed),
  name: String,
  role: String, // "user" or "admin"
  created_at: Date,
  updated_at: Date
}
```

#### 2. movies
```javascript
{
  _id: ObjectId,
  show_id: String,
  type: String, // "Movie" or "TV Show"
  title: String,
  director: String,
  cast: [String], // Array of cast members
  country: String,
  date_added: String,
  release_year: Number,
  rating: String,
  duration: String,
  genres: [String], // Array of genres
  description: String,
  created_at: Date,
  updated_at: Date,
  view_count: Number,
  reviews: [Review] // Embedded reviews
}
```

#### 3. reviews
```javascript
{
  _id: ObjectId,
  movie_id: ObjectId, // Reference to movies collection
  user_id: ObjectId, // Reference to users collection
  user_name: String,
  rating: Number, // 1-5
  comment: String,
  created_at: Date,
  updated_at: Date
}
```

#### 4. watchlist
```javascript
{
  _id: ObjectId,
  user_id: ObjectId, // Reference to users collection
  movie_id: ObjectId, // Reference to movies collection
  added_at: Date
}
```

#### 5. watch_history
```javascript
{
  _id: ObjectId,
  user_id: ObjectId, // Reference to users collection
  movie_id: ObjectId, // Reference to movies collection
  watched_at: Date,
  progress: Number, // 0-100%
  completed: Boolean
}
```

### Indexes

**movies collection:**
- Compound index: `{title: 1, type: 1}`
- Text index: `{title: "text", description: "text", cast: "text", director: "text"}`
- Single index: `{release_year: -1}`
- Single index: `{genres: 1}`

**users collection:**
- Unique index: `{email: 1}`

**watchlist collection:**
- Compound unique index: `{user_id: 1, movie_id: 1}`

**watch_history collection:**
- Compound index: `{user_id: 1, watched_at: -1}`

**reviews collection:**
- Compound index: `{movie_id: 1, user_id: 1}`

## 🚀 Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- MongoDB 6.0+

### Installation

1. Clone the repository
```bash
git clone <repository-url>
cd endterm
```

2. Set up environment variables
```bash
# .env file (already created)
MONGODB_URI=mongodb://localhost:27017
DB_NAME=netflix_db
JWT_SECRET=your_super_secret_jwt_key_change_this_in_production
PORT=8888
VITE_PORT=5173
VITE_API_URL=http://localhost:8888
```

3. Install backend dependencies
```bash
cd backend
go mod download
```

4. Install frontend dependencies
```bash
cd ../frontend
npm install
```

5. Seed the database
```bash
cd ../backend/scripts
go run seed.go
```

This will:
- Import all movies from `netflix_titles.csv`
- Create test users:
  - Email: `admin@netflix.com`, Password: `admin123` (admin role)
  - Email: `user@netflix.com`, Password: `admin123` (user role)

### Running the Application

**Start Backend:**
```bash
cd backend
go run main.go
# Server runs on http://localhost:8080
```

**Start Frontend:**
```bash
cd frontend
npm run dev
# App runs on http://localhost:5173
```

## 📡 API Endpoints

### Authentication (2 endpoints)
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user

### Movies (5 endpoints)
- `GET /api/movies` - Get all movies (with pagination, filtering, sorting)
- `GET /api/movies/:id` - Get movie by ID
- `POST /api/movies` - Create movie (protected)
- `PUT /api/movies/:id` - Update movie (protected)
- `DELETE /api/movies/:id` - Delete movie (protected)

### Reviews (3 endpoints)
- `POST /api/movies/:id/reviews` - Add review (protected)
- `GET /api/movies/:id/reviews` - Get movie reviews
- `DELETE /api/reviews/:id` - Delete review (protected)

### Watchlist (3 endpoints)
- `POST /api/watchlist` - Add to watchlist (protected)
- `GET /api/watchlist` - Get user watchlist (protected)
- `DELETE /api/watchlist/:id` - Remove from watchlist (protected)

### Watch History (2 endpoints)
- `POST /api/history` - Add to history (protected)
- `GET /api/history` - Get user history (protected)

### Analytics (4 endpoints)
- `GET /api/analytics/popular` - Most watched movies (aggregation)
- `GET /api/analytics/by-genre` - Movies by genre statistics (aggregation)
- `GET /api/analytics/top-rated` - Top rated movies (aggregation)
- `GET /api/analytics/user-stats` - User statistics (aggregation, protected)

**Total: 19 endpoints** (exceeds requirement of 8-12)

## 🎯 Key Features

### MongoDB Advanced Features

1. **CRUD Operations** - Full create, read, update, delete operations across all collections

2. **Embedded Documents** - Reviews embedded in movies collection

3. **Referenced Documents** - Watchlist and history reference users and movies

4. **Advanced Operators:**
   - `$set` - Update movie fields
   - `$push` - Add review to movie
   - `$pull` - Remove review from movie
   - `$inc` - Increment view count

5. **Aggregation Pipelines:**
   - Popular movies with sorting and limiting
   - Genre statistics with `$unwind`, `$group`, `$sort`
   - Top rated with `$lookup`, `$match`, `$avg`
   - User statistics with multiple aggregations

6. **Indexes:**
   - Compound indexes for efficient queries
   - Text indexes for search functionality
   - Unique constraints

7. **Authentication & Authorization:**
   - JWT-based authentication
   - Role-based access control
   - Password hashing with bcrypt

## 📱 Frontend Pages

1. **Login Page** - User authentication
2. **Register Page** - User registration
3. **Home/Browse Page** - Browse movies with filters (type, genre, search, sort)
4. **Movie Detail Page** - Detailed movie information with reviews
5. **Watchlist Page** - User's saved movies
6. **Watch History Page** - User's watched movies
7. **Analytics Dashboard** - Statistics and aggregations

**Total: 7 pages** (exceeds requirement of 4-6)

## 🔒 Security Features

- Password hashing with bcrypt
- JWT token-based authentication
- Protected routes with middleware
- CORS configuration
- Input validation

## 📈 Performance Optimizations

- Compound indexes for common query patterns
- Text indexes for search
- Pagination for large datasets
- Efficient aggregation pipelines
- Connection pooling

## 🎨 UI/UX Features

- Netflix-inspired dark theme
- Responsive design
- Loading states
- Error handling
- Success notifications
- Intuitive navigation

## 🧪 Testing

### Test Users
- **Admin:** admin@netflix.com / admin123
- **User:** user@netflix.com / admin123

### Test Scenarios
1. Register new user
2. Login with existing user
3. Browse and filter movies
4. View movie details
5. Add review
6. Add to watchlist
7. Mark as watched
8. View analytics

## 📝 Additional Features (Bonus Points)

✅ **Environment Configuration** - `.env` file usage
✅ **Proper Error Handling** - Centralized error responses
✅ **Pagination, Filtering, Sorting** - Advanced query parameters
✅ **Compound Indexes** - Multiple optimized indexes
✅ **Text Search** - Full-text search capability
✅ **Aggregation Framework** - Complex multi-stage pipelines
✅ **Both Embedded & Referenced Models** - Hybrid approach

## 🤝 Contributing

This is a final project for Advanced Databases (NoSQL) course at AITU.

## 📄 License

This project is created for educational purposes.

## 👨‍💻 Authors

Student Name: Alnur Shldenov
Course: Advanced Databases (NoSQL)
Institution: AITU

Student Name: Yerlan Utepbergenov
Course: Advanced Databases (NoSQL)
Institution: AITU

## 📚 Dataset

The project uses the Netflix Movies and TV Shows dataset from Kaggle, containing information about movies and TV shows available on Netflix.

Dataset: [netflix_titles.csv](netflix_titles.csv)
