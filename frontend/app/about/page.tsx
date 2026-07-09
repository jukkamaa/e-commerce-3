import Link from 'next/link';

export const metadata = {
  title: 'About Us | I Love Shopping',
  description: 'Learn about our store mission, meeting our leadership team, and discovering our brand values.',
};

export default function AboutPage() {
  const team = [
    { name: 'John Doe', role: 'CEO & Founder', image: '👤' },
    { name: 'Jane Smith', role: 'CTO', image: '💻' },
    { name: 'Marcus Aurelius', role: 'Head of Customer Service', image: '🛡️' },
  ];

  return (
    <div className="max-w-5xl mx-auto px-6 py-16 text-gray-800">
      {/* Hero Header */}
      <section className="text-center max-w-3xl mx-auto mb-16" aria-labelledby="about-title">
        <h1 id="about-title" className="text-4xl font-extrabold text-gray-900 tracking-tight sm:text-5xl">Our Mission & Vision</h1>
        <p className="mt-4 text-base sm:text-lg text-gray-500 leading-relaxed">
          We build robust, delightful, and secure e-commerce systems, bringing customers premium products with absolute transparency and ultra-fast logistics.
        </p>
      </section>

      {/* Corporate values */}
      <section className="grid grid-cols-1 md:grid-cols-3 gap-8 mb-20">
        <div className="bg-white p-8 rounded-2xl border border-gray-150 shadow-2xs text-center">
          <span className="text-4xl block mb-4" aria-hidden="true">🛡️</span>
          <h2 className="text-lg font-bold text-gray-900 mb-2">Absolute Security</h2>
          <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
            All customer data, credentials, and payment details are encrypted and locked. Rate-limiters prevent service disruption.
          </p>
        </div>
        <div className="bg-white p-8 rounded-2xl border border-gray-150 shadow-2xs text-center">
          <span className="text-4xl block mb-4" aria-hidden="true">🚚</span>
          <h2 className="text-lg font-bold text-gray-900 mb-2">Speedy Dispatch</h2>
          <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
            Orders processed automatically via asynchronous messaging queues ensure fast shipping.
          </p>
        </div>
        <div className="bg-white p-8 rounded-2xl border border-gray-150 shadow-2xs text-center">
          <span className="text-4xl block mb-4" aria-hidden="true">💬</span>
          <h2 className="text-lg font-bold text-gray-900 mb-2">Honest Reviews</h2>
          <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
            Only verified purchasers can submit text ratings. Reviews are sorted dynamically by community helpfulness scores.
          </p>
        </div>
      </section>

      {/* Leadership team grid */}
      <section className="mb-20" aria-labelledby="team-title">
        <h2 id="team-title" className="text-2xl sm:text-3xl font-extrabold text-gray-950 text-center mb-10 tracking-tight">Meet the Team</h2>
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-8">
          {team.map((member, idx) => (
            <div key={idx} className="bg-white rounded-2xl border border-gray-200 overflow-hidden shadow-2xs p-6 text-center">
              <div className="w-20 h-20 bg-blue-50 rounded-full flex items-center justify-center text-4xl mx-auto mb-4">
                {member.image}
              </div>
              <h3 className="text-base font-bold text-gray-900">{member.name}</h3>
              <p className="text-xs text-gray-500 mt-1 font-semibold">{member.role}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Social networks section */}
      <section className="text-center border-t border-gray-200 pt-12" aria-labelledby="socials-title">
        <h2 id="socials-title" className="text-lg font-bold text-gray-950 mb-4">Follow Our Journey</h2>
        <div className="flex justify-center space-x-6">
          <Link
            href="https://github.com"
            target="_blank"
            rel="noopener noreferrer"
            className="text-gray-500 hover:text-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-500 rounded p-1 text-sm font-semibold transition"
            aria-label="Visit our Github repository (opens in new tab)"
          >
            GitHub
          </Link>
          <Link
            href="https://twitter.com"
            target="_blank"
            rel="noopener noreferrer"
            className="text-gray-500 hover:text-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 rounded p-1 text-sm font-semibold transition"
            aria-label="Visit our Twitter account (opens in new tab)"
          >
            Twitter
          </Link>
          <Link
            href="https://linkedin.com"
            target="_blank"
            rel="noopener noreferrer"
            className="text-gray-500 hover:text-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 rounded p-1 text-sm font-semibold transition"
            aria-label="Visit our LinkedIn organization page (opens in new tab)"
          >
            LinkedIn
          </Link>
        </div>
      </section>
    </div>
  );
}
