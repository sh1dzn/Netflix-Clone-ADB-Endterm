# Setup Instructions

## Prerequisites

Before starting, ensure you have:
- **Go 1.21+** installed ([Download](https://go.dev/dl/))
- **Node.js 18+** installed ([Download](https://nodejs.org/))
- **MongoDB** running on `localhost:27017` ([Download](https://www.mongodb.com/try/download/community))

## Quick Start Guide

### Step 1: Configure MongoDB Connection

The `.env` file is already configured with default MongoDB settings:

```env
MONGODB_URI=mongodb://localhost:27017
DB_NAME=netflix_db
JWT_SECRET=your_super_secret_jwt_key_change_this_in_production
PORT=8080
```

**⚠️ Important:** If your MongoDB is running on a different host or port, update the `MONGODB_URI` in the `.env` file.

If you have a MongoDB Atlas connection string, replace it like this:
```env
MONGODB_URI=mongodb+srv://username:password@cluster.mongodb.net/
```

### Step 2: Install Backend Dependencies

```bash
cd backend
go mod download
```

This will download all Go dependencies specified in `go.mod`.

### Step 3: Install Frontend Dependencies

```bash
cd ../frontend
npm install
```

This will install all Node.js packages from `package.json`.

### Step 4: Seed the Database

```bash
cd ../backend/scripts
go run seed.go
```

This script will:
- Connect to MongoDB
- Clear existing data
- Import all movies from `netflix_titles.csv` (8,807 movies/TV shows)
- Create test users:
  - **Email:** admin@netflix.com, **Password:** admin123 (Admin)
  - **Email:** user@netflix.com, **Password:** admin123 (Regular User)

Expected output:
```
Connected to MongoDB
Cleared existing movies
Inserted 100 movies
Inserted 100 movies
...
Test users created (admin@netflix.com and user@netflix.com, both with password: admin123)
✅ Database seeded successfully!
📊 Total movies imported: 8807
👥 Test users created: admin@netflix.com, user@netflix.com
🔑 Password for both: admin123
```

### Step 5: Start the Backend Server

```bash
cd ..  # Go back to backend directory
go run main.go
```

Expected output:
```
Connected to MongoDB successfully!
Database indexes created successfully!
Server starting on port 8080...
```

Keep this terminal open. The backend will run on **http://localhost:8080**

### Step 6: Start the Frontend (New Terminal)

Open a new terminal window and run:

```bash
cd frontend
npm run dev
```

Expected output:
```
VITE v5.0.11  ready in 500 ms

➜  Local:   http://localhost:5173/
➜  Network: use --host to expose
```

### Step 7: Access the Application

Open your browser and navigate to: **http://localhost:5173**

## Test Accounts

Use these credentials to log in:

**Regular User:**
- Email: `user@netflix.com`
- Password: `admin123`

**Admin User:**
- Email: `admin@netflix.com`
- Password: `admin123`

## API Endpoints

The backend API is available at: **http://localhost:8080/api**

### Test the API

You can test if the backend is working:

```bash
# Get movies
curl http://localhost:8080/api/movies

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@netflix.com","password":"admin123"}'
```

## Project Structure

```
endterm/
├── backend/          # Go backend server
├── frontend/         # React + Vite frontend
├── netflix_titles.csv # Dataset
├── .env              # Environment variables
├── README.md         # Project documentation
├── REPORT.md         # Detailed report
└── SETUP.md          # This file
```

## Troubleshooting

### MongoDB Connection Error

**Problem:** `Failed to connect to MongoDB`

**Solutions:**
1. Ensure MongoDB is running: `mongod --version`
2. Check if MongoDB service is active
3. Verify `MONGODB_URI` in `.env` file
4. For Atlas, ensure IP whitelist is configured

### Port Already in Use

**Problem:** `port 8080: bind: address already in use`

**Solution:**
1. Kill the process using port 8080:
   ```bash
   # macOS/Linux
   lsof -ti:8080 | xargs kill -9

   # Windows
   netstat -ano | findstr :8080
   taskkill /PID <PID> /F
   ```
2. Or change the port in `.env` file

### Frontend Not Loading

**Problem:** Blank page or errors in console

**Solutions:**
1. Ensure backend is running first
2. Check browser console for errors (F12)
3. Verify API calls are going to correct backend URL
4. Try clearing browser cache

### CORS Errors

**Problem:** `CORS policy: No 'Access-Control-Allow-Origin' header`

**Solution:** This shouldn't happen as CORS is configured. If it does:
1. Ensure backend is running
2. Check that frontend is on `http://localhost:5173`
3. Restart both backend and frontend

### Dependencies Issues

**Problem:** `go: missing go.sum entry` or `npm ERR!`

**Solutions:**
```bash
# Go
cd backend
go mod tidy
go mod download

# Node.js
cd frontend
rm -rf node_modules package-lock.json
npm install
```

## Features to Test

1. **Authentication:**
   - Register new user
   - Login/Logout

2. **Movies:**
   - Browse movies
   - Filter by type, genre
   - Search movies
   - View movie details

3. **Reviews:**
   - Add review to movie
   - View reviews

4. **Watchlist:**
   - Add movie to watchlist
   - View watchlist
   - Remove from watchlist

5. **History:**
   - Mark movie as watched
   - View watch history

6. **Analytics:**
   - View popular movies
   - See genre statistics
   - Check top-rated movies
   - View personal statistics

## Next Steps

- Read [README.md](README.md) for detailed project overview
- Read [REPORT.md](REPORT.md) for technical documentation
- Explore the code in `backend/` and `frontend/` directories

## Need Help?

- Check MongoDB logs: Usually in `/var/log/mongodb/mongod.log`
- Check backend logs: Output in terminal where you ran `go run main.go`
- Check frontend logs: Browser console (F12)

## Stopping the Application

To stop the servers:
1. Press `Ctrl+C` in the backend terminal
2. Press `Ctrl+C` in the frontend terminal

MongoDB will continue running in the background.
