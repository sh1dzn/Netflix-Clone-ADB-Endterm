import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { moviesAPI, reviewsAPI, watchlistAPI, historyAPI } from '../services/api';
import './MovieDetail.css';

const MovieDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [movie, setMovie] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [reviewForm, setReviewForm] = useState({ rating: 5, comment: '' });
  const [submittingReview, setSubmittingReview] = useState(false);

  useEffect(() => {
    fetchMovie();
  }, [id]);

  const fetchMovie = async () => {
    try {
      setLoading(true);
      const response = await moviesAPI.getById(id);
      setMovie(response.data.data);
      setError('');
    } catch (err) {
      setError('Failed to fetch movie details');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleAddToWatchlist = async () => {
    try {
      await watchlistAPI.add(id);
      setSuccess('Added to watchlist!');
      setTimeout(() => setSuccess(''), 3000);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to add to watchlist');
    }
  };

  const handleMarkAsWatched = async () => {
    try {
      await historyAPI.add({ movie_id: id, progress: 100, completed: true });
      setSuccess('Marked as watched!');
      setTimeout(() => setSuccess(''), 3000);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to mark as watched');
    }
  };

  const handleSubmitReview = async (e) => {
    e.preventDefault();
    try {
      setSubmittingReview(true);
      await reviewsAPI.add(id, reviewForm);
      setReviewForm({ rating: 5, comment: '' });
      setSuccess('Review added successfully!');
      setTimeout(() => setSuccess(''), 3000);
      fetchMovie(); // Refresh to show new review
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to add review');
    } finally {
      setSubmittingReview(false);
    }
  };

  if (loading) return <div className="loading">Loading...</div>;
  if (error) return <div className="error">{error}</div>;
  if (!movie) return <div className="error">Movie not found</div>;

  return (
    <div className="movie-detail-page">
      <div className="container">
        <button onClick={() => navigate(-1)} className="btn btn-secondary back-btn">
          ← Back
        </button>

        {success && <div className="success">{success}</div>}

        <div className="movie-detail">
          <div className="movie-header">
            <div className="movie-poster-large">
              <div className="movie-type">{movie.type}</div>
            </div>

            <div className="movie-details">
              <h1>{movie.title}</h1>

              <div className="movie-meta-large">
                <span className="year">{movie.release_year}</span>
                <span className="rating">{movie.rating}</span>
                <span className="duration">{movie.duration}</span>
                <span className="views">{movie.view_count} views</span>
              </div>

              <div className="movie-genres-large">
                {movie.genres?.map((genre, idx) => (
                  <span key={idx} className="genre-tag">{genre}</span>
                ))}
              </div>

              <p className="movie-description">{movie.description}</p>

              <div className="movie-info-grid">
                {movie.director && (
                  <div className="info-item">
                    <strong>Director:</strong> {movie.director}
                  </div>
                )}
                {movie.cast && movie.cast.length > 0 && (
                  <div className="info-item">
                    <strong>Cast:</strong> {movie.cast.join(', ')}
                  </div>
                )}
                {movie.country && (
                  <div className="info-item">
                    <strong>Country:</strong> {movie.country}
                  </div>
                )}
              </div>

              <div className="movie-actions">
                <button onClick={handleMarkAsWatched} className="btn btn-primary">
                  ▶ Watch Now
                </button>
                <button onClick={handleAddToWatchlist} className="btn btn-secondary">
                  + My List
                </button>
              </div>
            </div>
          </div>

          <div className="reviews-section">
            <h2>Reviews ({movie.reviews?.length || 0})</h2>

            <form onSubmit={handleSubmitReview} className="review-form">
              <h3>Write a Review</h3>
              <div className="rating-input">
                <label>Rating:</label>
                <select
                  value={reviewForm.rating}
                  onChange={(e) => setReviewForm({ ...reviewForm, rating: parseFloat(e.target.value) })}
                >
                  <option value="5">⭐⭐⭐⭐⭐ (5)</option>
                  <option value="4">⭐⭐⭐⭐ (4)</option>
                  <option value="3">⭐⭐⭐ (3)</option>
                  <option value="2">⭐⭐ (2)</option>
                  <option value="1">⭐ (1)</option>
                </select>
              </div>
              <textarea
                placeholder="Write your review..."
                value={reviewForm.comment}
                onChange={(e) => setReviewForm({ ...reviewForm, comment: e.target.value })}
                required
                rows="4"
              />
              <button type="submit" className="btn btn-primary" disabled={submittingReview}>
                {submittingReview ? 'Submitting...' : 'Submit Review'}
              </button>
            </form>

            <div className="reviews-list">
              {movie.reviews && movie.reviews.length > 0 ? (
                movie.reviews.map((review) => (
                  <div key={review.id} className="review-card">
                    <div className="review-header">
                      <span className="review-author">{review.user_name}</span>
                      <span className="review-rating">
                        {'⭐'.repeat(Math.round(review.rating))}
                      </span>
                    </div>
                    <p className="review-comment">{review.comment}</p>
                    <span className="review-date">
                      {new Date(review.created_at).toLocaleDateString()}
                    </span>
                  </div>
                ))
              ) : (
                <p className="no-reviews">No reviews yet. Be the first to review!</p>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default MovieDetail;
