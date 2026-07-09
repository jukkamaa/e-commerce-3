import { apiFetch } from '@/lib/api';
import ProductGrid from '@/components/ProductGrid';
import { Product, Category } from '@/types';
import Link from 'next/link';

export const dynamic = 'force-dynamic';

export const metadata = {
  title: 'Home | I Love Shopping',
  description: 'Welcome to the premium B2C e-commerce platform. Shop the latest collections with secure payments and fast delivery.',
};

export default async function Home() {
  // Fetch Featured Categories (limit to 4)
  let featuredCategories: Category[] = [];
  try {
    const categoriesRes = await apiFetch('/categories', { next: { revalidate: 3600 } });
    if (categoriesRes.ok) {
      const categoriesData: { items: Category[] } = await categoriesRes.json();
      featuredCategories = categoriesData.items?.slice(0, 4) || [];
    }
  } catch (error) {
    console.warn("Failed to fetch categories:", error);
  }

  // Fetch Featured Products (limit to 8)
  let featuredProducts: Product[] = [];
  try {
    const productsRes = await apiFetch('/products?limit=8', { cache: 'no-store' });
    if (productsRes.ok) {
      const productsData: { items: Product[] } = await productsRes.json();
      featuredProducts = productsData.items || [];
    }
  } catch (error) {
    console.warn("Failed to fetch products:", error);
  }

  return (
    <div className="flex flex-col min-h-screen bg-gray-50 text-gray-800">
      {/* Hero Section - Gradient & Modern Callout */}
      <section className="relative overflow-hidden bg-gradient-to-br from-amber-400 via-orange-500 to-rose-600 text-white py-24 sm:py-32" aria-labelledby="hero-title">
        <div className="max-w-7xl mx-auto px-6 lg:px-8 text-center relative z-10">
          <h1 id="hero-title" className="text-4xl font-extrabold tracking-tight sm:text-5xl lg:text-6xl text-white drop-shadow-md">
            Summer Collection is Here
          </h1>
          <p className="mt-6 text-lg sm:text-xl max-w-2xl mx-auto text-amber-50/95 drop-shadow-sm leading-relaxed">
            Discover the latest trends in fashion, electronics, and home decor.
            Shop the new arrivals today and get free shipping on orders over €50.
          </p>
          <div className="mt-10 flex justify-center gap-4">
            <Link
              href="/products"
              className="px-8 py-3.5 text-sm font-bold text-rose-600 bg-white rounded-lg hover:bg-rose-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-rose-500 transition shadow-md"
              aria-label="Shop our catalog collections now"
            >
              Shop Now &rarr;
            </Link>
          </div>
        </div>
        {/* Background decorative blob */}
        <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] rounded-full bg-yellow-300/25 blur-3xl pointer-events-none" />
      </section>

      {/* Showcase Banner Collections */}
      <section className="max-w-7xl mx-auto px-6 lg:px-8 py-16 w-full" aria-labelledby="collections-title">
        <h2 id="collections-title" className="text-2xl sm:text-3xl font-extrabold text-gray-900 mb-8 tracking-tight">
          Trending Collections
        </h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
          {/* Collection 1 */}
          <div className="relative group rounded-2xl overflow-hidden shadow-sm hover:shadow-md transition-shadow bg-indigo-900 text-white min-h-[280px] flex flex-col justify-end p-8 border border-indigo-950">
            <div className="absolute inset-0 bg-gradient-to-t from-indigo-950/90 via-indigo-950/40 to-transparent z-1" />
            <div className="relative z-10 space-y-3">
              <span className="text-2xs font-bold uppercase tracking-widest text-indigo-300">New Arrival</span>
              <h3 className="text-xl sm:text-2xl font-bold">Smart Home Hub</h3>
              <p className="text-xs sm:text-sm text-indigo-100 max-w-md">
                Equip your living space with intelligent cleaners, speakers, and security gadgets.
              </p>
              <Link
                href="/products?category_id=74421b8c-55c3-4d40-9a25-e10b1a030005"
                className="inline-block mt-2 text-xs font-bold text-white hover:underline focus:outline-none focus:ring-2 focus:ring-indigo-500 rounded px-1"
                aria-label="Explore Smart Home Hub Collection"
              >
                Browse Products &rarr;
              </Link>
            </div>
            {/* Background design accents */}
            <span className="absolute top-6 right-6 text-7xl opacity-15 pointer-events-none" aria-hidden="true">🤖</span>
          </div>

          {/* Collection 2 */}
          <div className="relative group rounded-2xl overflow-hidden shadow-sm hover:shadow-md transition-shadow bg-blue-900 text-white min-h-[280px] flex flex-col justify-end p-8 border border-blue-950">
            <div className="absolute inset-0 bg-gradient-to-t from-blue-950/90 via-blue-950/40 to-transparent z-1" />
            <div className="relative z-10 space-y-3">
              <span className="text-2xs font-bold uppercase tracking-widest text-blue-300">Limited Offers</span>
              <h3 className="text-xl sm:text-2xl font-bold">Elite Tech Devices</h3>
              <p className="text-xs sm:text-sm text-blue-100 max-w-md">
                Experience maximum performance with premium laptops, smartphones, and noise-cancelling headphones.
              </p>
              <Link
                href="/products"
                className="inline-block mt-2 text-xs font-bold text-white hover:underline focus:outline-none focus:ring-2 focus:ring-blue-500 rounded px-1"
                aria-label="Explore Elite Tech Devices Collection"
              >
                Browse Products &rarr;
              </Link>
            </div>
            {/* Background design accents */}
            <span className="absolute top-6 right-6 text-7xl opacity-15 pointer-events-none" aria-hidden="true">💻</span>
          </div>
        </div>
      </section>

      {/* Featured Categories */}
      <section className="max-w-7xl mx-auto px-6 lg:px-8 py-8 w-full border-t border-gray-100" aria-labelledby="categories-title">
        <h2 id="categories-title" className="text-2xl sm:text-3xl font-extrabold text-gray-900 mb-8 tracking-tight">
          Shop by Category
        </h2>
        <div className="grid grid-cols-1 gap-y-8 sm:grid-cols-2 gap-x-6 lg:grid-cols-4">
          {featuredCategories.map((category) => (
            <Link 
              key={category.id} 
              href={`/products?category_id=${category.id}`} 
              className="group flex flex-col items-center bg-white p-6 rounded-xl border border-gray-200 hover:border-blue-500 hover:shadow-xs transition duration-150"
              aria-label={`View category ${category.name}`}
            >
              <div className="w-16 h-16 bg-blue-50 rounded-full flex items-center justify-center text-3xl group-hover:scale-105 transition-transform">
                {category.name.includes("Phone") || category.name.includes("Mobiil") ? "📱" :
                 category.name.includes("Lapt") || category.name.includes("Tieto") ? "💻" :
                 category.name.includes("Audio") || category.name.includes("Ään") ? "🎧" :
                 category.name.includes("Home") || category.name.includes("Koti") ? "🏠" :
                 category.name.toLowerCase().includes("gaming") ? "🎮" :
                 category.name.toLowerCase().includes("chair") || category.name.toLowerCase().includes("furniture") ? "🪑" : "📦"}
              </div>
              <h3 className="mt-4 text-base font-bold text-gray-800 group-hover:text-blue-600">
                {category.name}
              </h3>
            </Link>
          ))}
        </div>
      </section>

      {/* Featured Products */}
      <section className="bg-gray-100/50 py-16 border-t border-gray-100" aria-labelledby="products-title">
        <div className="max-w-7xl mx-auto px-6 lg:px-8">
          <div className="flex justify-between items-center mb-8">
            <h2 id="products-title" className="text-2xl sm:text-3xl font-extrabold text-gray-900 tracking-tight">
              Featured Products
            </h2>
            <Link href="/products" className="text-sm font-semibold text-blue-600 hover:text-blue-500 hover:underline">
              View all products &rarr;
            </Link>
          </div>
          <ProductGrid products={featuredProducts} />
        </div>
      </section>
    </div>
  );
}
