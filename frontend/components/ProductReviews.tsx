'use client';

import { useState, useEffect, useCallback } from 'react';
import { useAuth } from '@/context/AuthContext';
import api from '@/lib/api';
import { Review } from '@/types';
import StarRating from './StarRating';

interface ProductReviewsProps {
  productId: string;
}

export default function ProductReviews({ productId }: ProductReviewsProps) {
  const { user } = useAuth();
  const [reviews, setReviews] = useState<Review[]>([]);
  const [loading, setLoading] = useState(true);
  const [sortBy, setSortBy] = useState<'helpfulness' | 'newest'>('helpfulness');

  // Review form state
  const [rating, setRating] = useState(5);
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  const fetchReviews = useCallback(async () => {
    try {
      setLoading(true);
      const res = await api.get(`/products/${productId}/reviews?sort=${sortBy}`);
      setReviews(res.data.items || []);
    } catch (err) {
      console.error('Failed to load reviews:', err);
    } finally {
      setLoading(false);
    }
  }, [productId, sortBy]);

  useEffect(() => {
    fetchReviews();
  }, [fetchReviews]);

  const handleVote = async (reviewId: string, isHelpful: boolean) => {
    if (!user) {
      alert('You must be logged in to vote on reviews.');
      return;
    }
    try {
      await api.post(`/reviews/${reviewId}/vote`, { is_helpful: isHelpful });
      // Update local state directly or fetch reviews again
      fetchReviews();
    } catch (err) {
      console.error('Failed to register vote:', err);
    }
  };

  const handleToggleHide = async (review: Review) => {
    if (!user || user.role !== 'admin') return;
    const shouldHide = !review.is_hidden;
    const url = `/admin/reviews/${review.id}/${shouldHide ? 'hide' : 'show'}`;
    try {
      await api.patch(url);
      fetchReviews();
    } catch (err) {
      console.error('Failed to moderate review:', err);
      alert('Failed to moderate review');
    }
  };

  const handleDeleteReview = async (reviewId: string) => {
    if (!user || user.role !== 'admin') return;
    if (!confirm('Are you sure you want to permanently delete this review?')) return;
    try {
      await api.delete(`/admin/reviews/${reviewId}`);
      fetchReviews();
    } catch (err) {
      console.error('Failed to delete review:', err);
      alert('Failed to delete review');
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return;

    setError(null);
    setSuccess(false);
    setSubmitting(true);

    try {
      await api.post(`/products/${productId}/reviews`, {
        rating,
        title,
        body,
      });
      setSuccess(true);
      setTitle('');
      setBody('');
      setRating(5);
      fetchReviews();
    } catch (err: any) {
      const errMsg = err.response?.data?.error || 'Failed to submit review. Please try again.';
      setError(errMsg);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mt-16 border-t border-gray-200 pt-10">
      <h2 className="text-2xl font-bold tracking-tight text-gray-900">Customer Reviews</h2>

      <div className="mt-6 lg:grid lg:grid-cols-12 lg:gap-x-8">
        {/* Reviews List Column */}
        <div className="lg:col-span-7">
          {/* Sorting controls */}
          <div className="flex items-center justify-between border-b border-gray-100 pb-4 mb-6">
            <span className="text-sm text-gray-500">{reviews.length} reviews</span>
            <div className="flex items-center space-x-2">
              <label htmlFor="sortBy" className="text-sm text-gray-500">
                Sort by:
              </label>
              <select
                id="sortBy"
                value={sortBy}
                onChange={(e) => setSortBy(e.target.value as 'helpfulness' | 'newest')}
                className="text-sm font-medium text-gray-900 border-none bg-transparent focus:ring-0 cursor-pointer"
              >
                <option value="helpfulness">Most Helpful</option>
                <option value="newest">Newest</option>
              </select>
            </div>
          </div>

          {loading ? (
            <div className="text-center py-6 text-gray-500">Loading reviews...</div>
          ) : reviews.length === 0 ? (
            <div className="text-center py-6 text-gray-500">No reviews yet. Be the first to share your thoughts!</div>
          ) : (
            <div className="space-y-6 division-y division-gray-200">
              {reviews.map((review) => (
                <div key={review.id} className="pt-6 first:pt-0 border-b border-gray-100 pb-6">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-2">
                      <StarRating rating={review.rating} sizeClass="h-4 w-4" />
                      <h4 className="text-sm font-bold text-gray-900">{review.title}</h4>
                    </div>
                    <span className="text-xs text-gray-400">
                      {new Date(review.created_at).toLocaleDateString('fi-FI')}
                    </span>
                  </div>

                  <p className="mt-3 text-sm text-gray-700 whitespace-pre-line">{review.body}</p>

                  <div className="mt-4 flex items-center justify-between text-xs text-gray-500">
                    <span>By {review.user_email || 'Verified Buyer'}</span>
                    <div className="flex items-center space-x-3">
                      {user?.role === 'admin' && (
                        <>
                          <button
                            onClick={() => handleToggleHide(review)}
                            className="text-red-600 hover:text-red-500 font-bold focus:outline-none"
                          >
                            {review.is_hidden ? 'Approve' : 'Hide'}
                          </button>
                          <span className="text-gray-300">|</span>
                          <button
                            onClick={() => handleDeleteReview(review.id)}
                            className="text-red-600 hover:text-red-500 font-bold focus:outline-none"
                          >
                            Delete
                          </button>
                          <span className="text-gray-300">|</span>
                        </>
                      )}
                      <span>{review.helpful_count} found this helpful</span>
                      <button
                        onClick={() => handleVote(review.id, true)}
                        className="flex items-center space-x-1 text-blue-600 hover:text-blue-500 font-medium focus:outline-none"
                      >
                        <span>Helpful 👍</span>
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Write a Review Column */}
        <div className="mt-10 lg:mt-0 lg:col-span-5">
          <div className="bg-gray-50 rounded-lg p-6 border border-gray-100">
            <h3 className="text-lg font-bold text-gray-900 mb-4">Share your feedback</h3>

            {user ? (
              <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                  <div className="bg-red-50 text-red-700 p-3 rounded text-sm font-medium border border-red-200">
                    {error}
                  </div>
                )}
                {success && (
                  <div className="bg-green-50 text-green-700 p-3 rounded text-sm font-medium border border-green-200">
                    Review submitted successfully! Thank you.
                  </div>
                )}

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Rating</label>
                  <StarRating rating={rating} interactive={true} onChange={setRating} sizeClass="h-7 w-7" />
                </div>

                <div>
                  <label htmlFor="title" className="block text-sm font-medium text-gray-700">
                    Review Title
                  </label>
                  <input
                    id="title"
                    type="text"
                    required
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                    placeholder="Summarize your experience"
                  />
                </div>

                <div>
                  <label htmlFor="body" className="block text-sm font-medium text-gray-700">
                    Review Details
                  </label>
                  <textarea
                    id="body"
                    required
                    rows={4}
                    value={body}
                    onChange={(e) => setBody(e.target.value)}
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                    placeholder="What did you like or dislike? How does it perform?"
                  />
                </div>

                <button
                  type="submit"
                  disabled={submitting}
                  className="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
                >
                  {submitting ? 'Submitting...' : 'Submit Review'}
                </button>
              </form>
            ) : (
              <div className="text-center py-4 text-gray-500">
                <p className="text-sm">Please sign in to leave a review.</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
