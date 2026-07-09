import { apiFetch } from '@/lib/api';
import ProductGrid from '@/components/ProductGrid';
import FilterSidebar from '@/components/FilterSidebar';
import ProductSort from '@/components/ProductSort';
import { Product, Category } from '@/types';
import Link from 'next/link';
import type { Metadata } from 'next';

export const dynamic = 'force-dynamic';

export async function generateMetadata(props: {
  searchParams: Promise<{ q?: string }>;
}): Promise<Metadata> {
  const searchParams = await props.searchParams;
  const q = searchParams.q;
  const title = q ? `Search: ${q} | I Love Shopping` : 'Products Catalog | I Love Shopping';
  const finalTitle = title.length > 59 ? `${title.slice(0, 56)}...` : title;
  const description = q
    ? `Find the best deals for "${q}" on I Love Shopping. Shop electronics, fashion, and home decor.`
    : 'Browse our complete catalog of electronics, home decor, and fashion items with special deals and fast shipping.';
  return {
    title: finalTitle,
    description: description,
  };
}

export default async function ProductsPage(props: {
  searchParams: Promise<{ 
    q?: string; 
    category_id?: string; 
    min_price?: string; 
    max_price?: string; 
    sort?: string; 
    brand?: string; 
    min_rating?: string;
    layout?: string;
    page?: string;
  }>;
}) {
  const searchParams = await props.searchParams;
  const layout = searchParams.layout === 'list' ? 'list' : 'grid';
  const page = Math.max(1, parseInt(searchParams.page || '1', 10));
  const pageSize = 8; // Number of items to display per page

  // Filter out layout and page when forwarding parameters to API
  const apiParams = { ...searchParams };
  delete apiParams.layout;
  delete apiParams.page;

  const validParams = Object.entries(apiParams)
    .filter(([, v]) => v != null)
    .reduce((acc, [k, v]) => ({ ...acc, [k]: v }), {});
  const query = new URLSearchParams(validParams as Record<string, string>).toString();

  // Concurrent fetching: Fetch products, categories, and brands simultaneously
  const [productsRes, categoriesRes, brandsRes] = await Promise.all([
    apiFetch(`/products?${query}`, { cache: 'no-store' }),
    apiFetch(`/categories`, { next: { revalidate: 3600 } }),
    apiFetch(`/products/brands`, { next: { revalidate: 600 } })
  ]);

  let allProducts: Product[] = [];
  try {
    const productsData: { items: Product[] } = await productsRes.json();
    allProducts = productsData.items || [];
  } catch (err) {
    console.error("Failed to parse products response:", err);
  }

  let categories: Category[] = [];
  try {
    const categoriesData: { items: Category[] } = await categoriesRes.json();
    categories = categoriesData.items || [];
  } catch (err) {
    console.error("Failed to parse categories response:", err);
  }

  let brands: string[] = [];
  try {
    const brandsData: { items: string[] } = await brandsRes.json();
    brands = brandsData.items || [];
  } catch (err) {
    console.error("Failed to parse brands response:", err);
  }

  // Paginate list
  const totalItems = allProducts.length;
  const totalPages = Math.ceil(totalItems / pageSize) || 1;
  const currentPage = Math.min(page, totalPages);
  const slicedProducts = allProducts.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  // Helper to build URL for layout toggle & pagination while preserving existing query params
  const getQueryUrl = (paramsToMerge: Record<string, string | number | null>) => {
    const newParams = new URLSearchParams();
    Object.entries(searchParams).forEach(([k, v]) => {
      if (v != null) newParams.set(k, v);
    });
    Object.entries(paramsToMerge).forEach(([k, v]) => {
      if (v === null) {
        newParams.delete(k);
      } else {
        newParams.set(k, String(v));
      }
    });
    return `/products?${newParams.toString()}`;
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-10">
      <div className="flex flex-col lg:flex-row gap-x-8 gap-y-8">
        {/* Filter Sidebar */}
        <FilterSidebar categories={categories} brands={brands} />

        {/* Main Content Area */}
        <div className="flex-1">
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between border-b border-gray-200 pb-5 mb-6 gap-4">
            <h1 className="text-3xl font-extrabold text-gray-900 tracking-tight">
              {searchParams.q ? `Results for "${searchParams.q}"` : 'Product Catalog'}
            </h1>
            
            <div className="flex items-center space-x-4">
              {/* List / Grid layout toggle switch */}
              <div className="flex border border-gray-200 rounded-lg overflow-hidden bg-white p-0.5" role="group" aria-label="Catalog layout switch">
                <Link
                  href={getQueryUrl({ layout: 'grid' })}
                  className={`px-3 py-1.5 text-xs font-bold transition-colors flex items-center rounded-md ${
                    layout === 'grid' 
                      ? 'bg-blue-50 text-blue-600' 
                      : 'text-gray-500 hover:text-gray-700'
                  }`}
                  aria-label="Switch to Grid View"
                  aria-current={layout === 'grid' ? 'page' : undefined}
                >
                  <span className="mr-1">🎛️</span> Grid
                </Link>
                <Link
                  href={getQueryUrl({ layout: 'list' })}
                  className={`px-3 py-1.5 text-xs font-bold transition-colors flex items-center rounded-md ${
                    layout === 'list' 
                      ? 'bg-blue-50 text-blue-600' 
                      : 'text-gray-500 hover:text-gray-700'
                  }`}
                  aria-label="Switch to List View"
                  aria-current={layout === 'list' ? 'page' : undefined}
                >
                  <span className="mr-1">≡</span> List
                </Link>
              </div>

              {/* Product sorting */}
              <ProductSort />
            </div>
          </div>

          {/* Results stats */}
          <div className="mb-4 text-xs text-gray-500 font-semibold" aria-live="polite">
            Showing {totalItems > 0 ? (currentPage - 1) * pageSize + 1 : 0}–{Math.min(currentPage * pageSize, totalItems)} of {totalItems} items
          </div>

          {/* Catalog items display */}
          <ProductGrid products={slicedProducts} viewMode={layout} />

          {/* Pagination controls */}
          {totalPages > 1 && (
            <nav className="mt-12 flex justify-center items-center space-x-2" aria-label="Catalog pagination">
              {/* Previous page link */}
              {currentPage > 1 ? (
                <Link
                  href={getQueryUrl({ page: currentPage - 1 })}
                  className="px-4 py-2 border border-gray-300 rounded-md text-xs font-bold text-gray-700 bg-white hover:bg-gray-50 transition"
                  aria-label="Go to previous catalog page"
                >
                  &larr; Prev
                </Link>
              ) : (
                <span className="px-4 py-2 border border-gray-200 rounded-md text-xs font-bold text-gray-300 bg-gray-50 cursor-not-allowed select-none">
                  &larr; Prev
                </span>
              )}

              {/* Page number buttons */}
              {Array.from({ length: totalPages }, (_, idx) => {
                const pageNum = idx + 1;
                const isCurrent = pageNum === currentPage;
                return (
                  <Link
                    key={pageNum}
                    href={getQueryUrl({ page: pageNum })}
                    className={`px-3.5 py-2 border rounded-md text-xs font-bold transition ${
                      isCurrent
                        ? 'border-blue-600 bg-blue-600 text-white shadow-xs'
                        : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50'
                    }`}
                    aria-label={`Go to catalog page ${pageNum}`}
                    aria-current={isCurrent ? 'page' : undefined}
                  >
                    {pageNum}
                  </Link>
                );
              })}

              {/* Next page link */}
              {currentPage < totalPages ? (
                <Link
                  href={getQueryUrl({ page: currentPage + 1 })}
                  className="px-4 py-2 border border-gray-300 rounded-md text-xs font-bold text-gray-700 bg-white hover:bg-gray-50 transition"
                  aria-label="Go to next catalog page"
                >
                  Next &rarr;
                </Link>
              ) : (
                <span className="px-4 py-2 border border-gray-200 rounded-md text-xs font-bold text-gray-300 bg-gray-50 cursor-not-allowed select-none">
                  Next &rarr;
                </span>
              )}
            </nav>
          )}
        </div>
      </div>
    </div>
  );
}