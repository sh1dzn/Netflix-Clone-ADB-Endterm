import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL
  ? `${import.meta.env.VITE_API_URL}/api`
  : 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Auth API
export const authAPI = {
  register: (data) => api.post('/auth/register', data),
  login: (data) => api.post('/auth/login', data),
};

// Movies API
export const moviesAPI = {
  getAll: (params) => api.get('/movies', { params }),
  getById: (id) => api.get(`/movies/${id}`),
  create: (data) => api.post('/movies', data),
  update: (id, data) => api.put(`/movies/${id}`, data),
  delete: (id) => api.delete(`/movies/${id}`),
};

// Reviews API
export const reviewsAPI = {
  add: (movieId, data) => api.post(`/movies/${movieId}/reviews`, data),
  getByMovie: (movieId) => api.get(`/movies/${movieId}/reviews`),
  delete: (reviewId) => api.delete(`/reviews/${reviewId}`),
};

// Watchlist API
export const watchlistAPI = {
  add: (movieId) => api.post('/watchlist', { movie_id: movieId }),
  getAll: () => api.get('/watchlist'),
  remove: (id) => api.delete(`/watchlist/${id}`),
};

// History API
export const historyAPI = {
  add: (data) => api.post('/history', data),
  getAll: () => api.get('/history'),
};

// Analytics API
export const analyticsAPI = {
  getPopular: () => api.get('/analytics/popular'),
  getByGenre: () => api.get('/analytics/by-genre'),
  getTopRated: () => api.get('/analytics/top-rated'),
  getUserStats: () => api.get('/analytics/user-stats'),
};

export default api;
