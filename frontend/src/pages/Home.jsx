import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { moviesAPI } from '../services/api';
import './Home.css';

const Home = () => {
  const [movies, setMovies] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [filters, setFilters] = useState({
    page: 1,
    limit: 20,
    type: '',
    genre: '',
    search: '',
    sort_by: 'release_year',
    sort_order: 'desc',
  });
  const [totalPages, setTotalPages] = useState(1);
  const [genres, setGenres] = useState([]);

  useEffect(() => {
    fetchMovies();
  }, [filters]);

  const fetchMovies = async () => {
    try {
      setLoading(true);
      const response = await moviesAPI.getAll(filters);
      const { movies, total_pages } = response.data.data;
      setMovies(movies || []);
      setTotalPages(total_pages);

      // Extract unique genres
      const allGenres = new Set();
      movies?.forEach(movie => {
        movie.genres?.forEach(genre => allGenres.add(genre));
      });
      setGenres([...allGenres].sort());

      setError('');
    } catch (err) {
      setError('Failed to fetch movies');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleFilterChange = (key, value) => {
    setFilters(prev => ({ ...prev, [key]: value, page: 1 }));
  };

  const handlePageChange = (newPage) => {
    setFilters(prev => ({ ...prev, page: newPage }));
    window.scrollTo(0, 0);
  };

  return (
    <div className="home-page">
      <div className="container">
        <div className="filters-section">
          <div className="search-bar">
            <input
              type="text"
              placeholder="Search movies and TV shows..."
              value={filters.search}
              onChange={(e) => handleFilterChange('search', e.target.value)}
            />
          </div>

          <div className="filters">
            <select
              value={filters.type}
              onChange={(e) => handleFilterChange('type', e.target.value)}
            >
              <option value="">All Types</option>
              <option value="Movie">Movies</option>
              <option value="TV Show">TV Shows</option>
            </select>

            <select
              value={filters.genre}
              onChange={(e) => handleFilterChange('genre', e.target.value)}
            >
              <option value="">All Genres</option>
              {genres.map(genre => (
                <option key={genre} value={genre}>{genre}</option>
              ))}
            </select>

            <select
              value={filters.sort_by}
              onChange={(e) => handleFilterChange('sort_by', e.target.value)}
            >
              <option value="release_year">Release Year</option>
              <option value="title">Title</option>
              <option value="view_count">Most Watched</option>
            </select>

            <select
              value={filters.sort_order}
              onChange={(e) => handleFilterChange('sort_order', e.target.value)}
            >
              <option value="desc">Descending</option>
              <option value="asc">Ascending</option>
            </select>
          </div>
        </div>

        {error && <div className="error">{error}</div>}

        {loading ? (
          <div className="loading">Loading movies...</div>
        ) : (
          <>
            <div className="movies-grid">
              {movies.map((movie) => (
                <Link key={movie.id} to={`/movie/${movie.id}`} className="movie-card">
                  <div className="movie-poster">
                    <div className="movie-type">{movie.type}</div>
                  </div>
                  <div className="movie-info">
                    <h3>{movie.title}</h3>
                    <div className="movie-meta">
                      <span>{movie.release_year}</span>
                      <span>{movie.rating}</span>
                    </div>
                    <div className="movie-genres">
                      {movie.genres?.slice(0, 2).map((genre, idx) => (
                        <span key={idx} className="genre-tag">{genre}</span>
                      ))}
                    </div>
                  </div>
                </Link>
              ))}
            </div>

            {totalPages > 1 && (
              <div className="pagination">
                <button
                  onClick={() => handlePageChange(filters.page - 1)}
                  disabled={filters.page === 1}
                  className="btn btn-secondary"
                >
                  Previous
                </button>
                <span className="page-info">
                  Page {filters.page} of {totalPages}
                </span>
                <button
                  onClick={() => handlePageChange(filters.page + 1)}
                  disabled={filters.page === totalPages}
                  className="btn btn-secondary"
                >
                  Next
                </button>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
};

export default Home;
