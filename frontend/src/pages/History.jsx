import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { historyAPI } from '../services/api';
import './List.css';

const History = () => {
  const [history, setHistory] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchHistory();
  }, []);

  const fetchHistory = async () => {
    try {
      setLoading(true);
      const response = await historyAPI.getAll();
      setHistory(response.data.data || []);
      setError('');
    } catch (err) {
      setError('Failed to fetch watch history');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) return <div className="loading">Loading...</div>;

  return (
    <div className="list-page">
      <div className="container">
        <h1>Watch History</h1>

        {error && <div className="error">{error}</div>}

        {history.length === 0 ? (
          <div className="empty-state">
            <p>Your watch history is empty</p>
            <Link to="/" className="btn btn-primary">Browse Movies</Link>
          </div>
        ) : (
          <div className="list-grid">
            {history.map((item) => (
              <div key={item.id} className="list-item">
                <Link to={`/movie/${item.movie?.id}`} className="list-item-content">
                  <div className="list-item-poster">
                    <div className="movie-type">{item.movie?.type}</div>
                    {item.completed && (
                      <div className="completed-badge">✓ Completed</div>
                    )}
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
                    <div className="watch-info">
                      <span>Watched: {new Date(item.watched_at).toLocaleDateString()}</span>
                      <span>Progress: {item.progress}%</span>
                    </div>
                  </div>
                </Link>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default History;
