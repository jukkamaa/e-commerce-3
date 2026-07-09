import Link from 'next/link';

export const metadata = {
  title: 'Page Not Found | I Love Shopping',
  description: 'Sorry, the page you are looking for does not exist or has been moved.',
};

export default function NotFound() {
  return (
    <div className="min-h-[75vh] flex flex-col items-center justify-center text-center px-6 bg-gray-50 text-gray-800">
      <div className="space-y-6 max-w-md">
        <span className="text-7xl block animate-bounce" role="img" aria-label="Warning symbol">🕵️‍♂️</span>
        <h1 className="text-4xl font-extrabold text-gray-900 tracking-tight sm:text-5xl">404 - Page Not Found</h1>
        <p className="text-sm sm:text-base text-gray-500 leading-relaxed">
          Sorry, we couldn&apos;t find the page you were looking for. It might have been moved, deleted, or never existed in the first place.
        </p>
        <div className="pt-4 flex justify-center gap-4">
          <Link
            href="/"
            className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-sm py-2.5 px-6 rounded-lg shadow-sm transition"
            aria-label="Return to E-Shop home page"
          >
            Go Home
          </Link>
          <Link
            href="/products"
            className="bg-white border border-gray-300 text-gray-700 font-bold text-sm py-2.5 px-6 rounded-lg shadow-2xs hover:bg-gray-50 transition"
            aria-label="View our product catalog catalog"
          >
            Search Products
          </Link>
        </div>
      </div>
    </div>
  );
}
