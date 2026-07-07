'use client';

import { useState } from 'react';

export default function ContactPage() {
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [subject, setSubject] = useState('');
  const [message, setMessage] = useState('');
  
  const [emailError, setEmailError] = useState('');
  const [success, setSuccess] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setEmailError('');
    setSuccess(false);

    // Simple Email Regex Validation
    const emailRegex = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;
    if (!emailRegex.test(email)) {
      setEmailError('Please specify a valid email address.');
      return;
    }

    setSubmitting(true);

    // Simulate sending form submission to customer service backend
    setTimeout(() => {
      setSubmitting(false);
      setSuccess(true);
      setName('');
      setEmail('');
      setSubject('');
      setMessage('');
    }, 800);
  };

  return (
    <div className="max-w-3xl mx-auto px-6 py-16">
      <div className="text-center mb-10">
        <h1 className="text-3xl font-extrabold text-gray-900 tracking-tight">Contact Customer Service</h1>
        <p className="mt-2 text-sm text-gray-500">Have questions about payments, delivery, or refunds? Get in touch with our team.</p>
      </div>

      <div className="bg-white rounded-xl border border-gray-200 shadow-xs p-6 sm:p-10">
        {success && (
          <div className="mb-6 rounded-lg bg-green-50 p-4 border border-green-200 text-green-800 text-sm font-semibold" role="alert">
            ✓ Message sent successfully! Our customer support team will reply within 24 hours.
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-6">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
              <label htmlFor="full-name" className="block text-sm font-bold text-gray-700">Full Name *</label>
              <input
                id="full-name"
                type="text"
                required
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Jane Doe"
                className="mt-1 block w-full rounded-lg border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 shadow-2xs"
              />
            </div>
            <div>
              <label htmlFor="email-address" className="block text-sm font-bold text-gray-700">Email Address *</label>
              <input
                id="email-address"
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="jane@example.com"
                className="mt-1 block w-full rounded-lg border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 shadow-2xs"
              />
              {emailError && <p className="text-red-600 text-xs font-semibold mt-1">⚠️ {emailError}</p>}
            </div>
          </div>

          <div>
            <label htmlFor="subject" className="block text-sm font-bold text-gray-700">Subject *</label>
            <input
              id="subject"
              type="text"
              required
              value={subject}
              onChange={(e) => setSubject(e.target.value)}
              placeholder="Question about order delivery"
              className="mt-1 block w-full rounded-lg border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 shadow-2xs"
            />
          </div>

          <div>
            <label htmlFor="message" className="block text-sm font-bold text-gray-700">Message details *</label>
            <textarea
              id="message"
              required
              rows={5}
              value={message}
              onChange={(e) => setMessage(e.target.value)}
              placeholder="Please describe your query in detail..."
              className="mt-1 block w-full rounded-lg border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 shadow-2xs"
            />
          </div>

          <button
            type="submit"
            disabled={submitting}
            className="w-full flex justify-center py-3 px-4 border border-transparent rounded-lg shadow-sm text-sm font-bold text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 transition"
          >
            {submitting ? 'Sending...' : 'Send Message'}
          </button>
        </form>
      </div>
    </div>
  );
}
