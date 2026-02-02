import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { watchlistAPI } from '../services/api';
import './List.css';

const Watchlist = () => {
  const [watchlist, setWatchlist] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchWatchlist();
  }, []);

  const fetchWatchlist = async () => {
    try {
      setLoading(true);
      const response = await watchlistAPI.getAll();
      setWatchlist(response.data.data || []);
      setError('');
    } catch (err) {
      setError('Failed to fetch watchlist');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleRemove = async (id) => {
    try {
      await watchlistAPI.remove(id);
      fetchWatchlist();
    } catch (err) {
      setError('Failed to remove from watchlist');
    }
  };

  if (loading) return <div className="loading">Loading...</div>;

  return (
    <div className="list-page">
      <div className="container">
        <h1>My Watchlist</h1>

        {error && <div className="error">{error}</div>}

        {watchlist.length === 0 ? (
          <div className="empty-state">
            <p>Your watchlist is empty</p>
            <Link to="/" className="btn btn-primary">Browse Movies</Link>
          </div>
        ) : (
          <div className="list-grid">
            {watchlist.map((item) => (
              <div key={item.id} className="list-item">
                <Link to={`/movie/${item.movie?.id}`} className="list-item-content">
                  <div className="list-item-poster">
                    <div className="movie-type">{item.movie?.type}</div>
                  </div>
                  <div className="list-item-info">
                    <h3>{item.movie?.title}</h3>
                    <div className="list-item-meta">
                      <span>{item.movie?.release_year}</span>
                      <span>{item.movie?.rating}</span>
                    </div>
                    <p className="list-item-description">
                      {item.movie?.description?.substring(0, 100)}...
                    </p>
                  </div>
                </Link>
                <button
                  onClick={() => handleRemove(item.id)}
                  className="btn btn-secondary remove-btn"
                >
                  Remove
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default Watchlist;
