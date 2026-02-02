import { useState, useEffect } from 'react';
import { analyticsAPI } from '../services/api';
import './Analytics.css';

const Analytics = () => {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [popularMovies, setPopularMovies] = useState([]);
  const [genreStats, setGenreStats] = useState([]);
  const [topRated, setTopRated] = useState([]);
  const [userStats, setUserStats] = useState(null);

  useEffect(() => {
    fetchAnalytics();
  }, []);

  const fetchAnalytics = async () => {
    try {
      setLoading(true);

      const [popular, genres, rated, user] = await Promise.all([
        analyticsAPI.getPopular(),
        analyticsAPI.getByGenre(),
        analyticsAPI.getTopRated(),
        analyticsAPI.getUserStats(),
      ]);

      setPopularMovies(popular.data.data || []);
      setGenreStats(genres.data.data || []);
      setTopRated(rated.data.data || []);
      setUserStats(user.data.data || null);

      setError('');
    } catch (err) {
      setError('Failed to fetch analytics');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) return <div className="loading">Loading analytics...</div>;
  if (error) return <div className="error">{error}</div>;

  return (
    <div className="analytics-page">
      <div className="container">
        <h1>Analytics Dashboard</h1>

        <div className="analytics-grid">
          {/* User Stats */}
          <div className="analytics-card user-stats">
            <h2>My Statistics</h2>
            <div className="stats-grid">
              <div className="stat-item">
                <div className="stat-value">
                  {userStats?.watchlist_count || 0}
                </div>
                <div className="stat-label">In Watchlist</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">
                  {userStats?.history?.total_watched || 0}
                </div>
                <div className="stat-label">Movies Watched</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">
                  {userStats?.history?.total_completed || 0}
                </div>
                <div className="stat-label">Completed</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">
                  {userStats?.reviews?.total || 0}
                </div>
                <div className="stat-label">Reviews Written</div>
              </div>
            </div>
            {userStats?.reviews?.avg_rating && (
              <div className="avg-rating">
                <span>Your Avg Rating: </span>
                <span className="rating-value">
                  {'⭐'.repeat(Math.round(userStats.reviews.avg_rating))}
                  ({userStats.reviews.avg_rating.toFixed(1)})
                </span>
              </div>
            )}
          </div>

          {/* Popular Movies */}
          <div className="analytics-card">
            <h2>Most Popular Movies</h2>
            <div className="chart-list">
              {popularMovies.slice(0, 5).map((movie, idx) => (
                <div key={movie._id} className="chart-item">
                  <span className="rank">#{idx + 1}</span>
                  <span className="title">{movie.title}</span>
                  <span className="value">{movie.view_count} views</span>
                </div>
              ))}
            </div>
          </div>

          {/* Top Rated */}
          <div className="analytics-card">
            <h2>Top Rated Movies</h2>
            <div className="chart-list">
              {topRated.slice(0, 5).map((movie, idx) => (
                <div key={movie.movie_id} className="chart-item">
                  <span className="rank">#{idx + 1}</span>
                  <span className="title">{movie.title}</span>
                  <span className="value">
                    {'⭐'.repeat(Math.round(movie.avg_rating))}
                    ({movie.avg_rating.toFixed(1)})
                  </span>
                </div>
              ))}
            </div>
          </div>

          {/* Genre Statistics */}
          <div className="analytics-card genre-stats">
            <h2>Movies by Genre</h2>
            <div className="genre-bars">
              {genreStats.slice(0, 10).map((genre) => (
                <div key={genre.genre} className="genre-bar-item">
                  <div className="genre-info">
                    <span className="genre-name">{genre.genre}</span>
                    <span className="genre-count">{genre.count} movies</span>
                  </div>
                  <div className="bar-container">
                    <div
                      className="bar-fill"
                      style={{
                        width: `${(genre.count / genreStats[0].count) * 100}%`,
                      }}
                    ></div>
                  </div>
                  <div className="genre-meta">
                    <span>Total Views: {genre.total_views}</span>
                    <span>Avg: {Math.round(genre.avg_views)}</span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Analytics;
