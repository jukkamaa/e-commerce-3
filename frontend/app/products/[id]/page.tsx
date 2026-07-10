/**
 * Product Detail Page (PDP).
 * Uses dynamic routing to fetch and display a specific product.
 */
import { apiFetch } from '@/lib/api';
import { notFound } from 'next/navigation';
import { Product } from '@/types';
import AddToCartButton from '@/components/AddToCartButton';
import StarRating from '@/components/StarRating';
import ProductReviews from '@/components/ProductReviews';
import ProductImageGallery from '@/components/ProductImageGallery';
import ProductCard from '@/components/ProductCard';

export default async function ProductPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  // Fetch specific product by ID
  const res = await apiFetch(`/products/${id}`, { cache: 'no-store' });

  // If the backend returns 404 (via our Sentinel error), trigger Next.js 404 page
  if (res.status === 404) {
    notFound();
  }

  if (!res.ok) {
    throw new Error('Failed to fetch product');
  }

  const product: Product = await res.json();

  // Fetch related products (same category)
  let relatedProducts: Product[] = [];
  if (product.category_id) {
    try {
      const relatedRes = await apiFetch(`/products?category_id=${product.category_id}`, { cache: 'no-store' });
      if (relatedRes.ok) {
        const data = await relatedRes.json();
        relatedProducts = (data.items || []).filter((p: Product) => p.id !== product.id).slice(0, 4);
      }
    } catch (err) {
      console.error("Failed to fetch related products:", err);
    }
  }

  // Fallback to top products if fewer than 4 items are found
  if (relatedProducts.length < 4) {
    try {
      const fallbackRes = await apiFetch(`/products`, { cache: 'no-store' });
      if (fallbackRes.ok) {
        const data = await fallbackRes.json();
        const fallbackItems = (data.items || []).filter((p: Product) => 
          p.id !== product.id && 
          !relatedProducts.some(rp => rp.id === p.id)
        );
        relatedProducts = [...relatedProducts, ...fallbackItems].slice(0, 4);
      }
    } catch (err) {
      console.error("Failed to fetch fallback products:", err);
    }
  }

  // Price formatting
  const formattedPrice = new Intl.NumberFormat('fi-FI', {
    style: 'currency',
    currency: 'EUR',
  }).format(parseFloat(product.price));

  return (
    <div className="max-w-7xl mx-auto px-4 py-10">
      <div className="lg:grid lg:grid-cols-2 lg:gap-x-8">
        {/* Product Images Gallery */}
        <ProductImageGallery images={product.images} name={product.name} />

        {/* Product Info */}
        <div className="mt-10 px-4 sm:px-0 sm:mt-16 lg:mt-0">
          <h1 className="text-3xl font-bold tracking-tight text-gray-900">{product.name}</h1>
          <p className="text-xl text-gray-500">{product.brand}</p>

          {/* Average rating indicator */}
          {product.avg_rating > 0 && (
            <div className="mt-2 flex items-center space-x-2">
              <StarRating rating={product.avg_rating} sizeClass="h-5 w-5" />
              <span className="text-sm font-medium text-gray-500">
                ({product.avg_rating.toFixed(1)} / 5.0)
              </span>
            </div>
          )}
          
          <div className="mt-3">
            <h2 className="sr-only">Product information</h2>
            <p className="text-3xl tracking-tight text-gray-900">{formattedPrice}</p>
          </div>

          <div className="mt-6">
            <h3 className="sr-only">Description</h3>
            <p className="text-base text-gray-700">{product.description}</p>
          </div>

          {/* Render dynamic JSONB attributes */}
          <section className="mt-10">
            <h3 className="text-sm font-medium text-gray-900">Specifications</h3>
            <div className="mt-4 border-t border-gray-200 pt-4">
              <dl className="grid grid-cols-1 gap-y-4 sm:grid-cols-2">
                {Object.entries(product.attributes).map(([key, value]) => (
                  <div key={key}>
                    <dt className="text-sm text-gray-500 capitalize">{key.replace('_', ' ')}</dt>
                    <dd className="text-sm font-medium text-gray-900">{String(value)}</dd>
                  </div>
                ))}
              </dl>
            </div>
          </section>

          {/* Render package weights and dimensions in both metric and imperial units if present */}
          {(product.weight_metric || product.width_metric) && (
            <section className="mt-6 border-t border-gray-200 pt-6">
              <h3 className="text-sm font-medium text-gray-900">Shipping & Dimensions</h3>
              <div className="mt-4">
                <dl className="grid grid-cols-1 gap-y-4 sm:grid-cols-2">
                  {product.weight_metric && (
                    <div>
                      <dt className="text-sm text-gray-500">Weight</dt>
                      <dd className="text-sm font-medium text-gray-900">
                        {product.weight_metric.toFixed(2)} kg / {product.weight_imperial?.toFixed(2)} lbs
                      </dd>
                    </div>
                  )}
                  {product.width_metric && (
                    <div>
                      <dt className="text-sm text-gray-500">Dimensions (W x H x D)</dt>
                      <dd className="text-sm font-medium text-gray-900">
                        {product.width_metric.toFixed(1)} x {product.height_metric?.toFixed(1)} x {product.depth_metric?.toFixed(1)} cm
                        <span className="text-gray-400 block sm:inline sm:ml-2">
                          ({product.width_imperial?.toFixed(1)} x {product.height_imperial?.toFixed(1)} x {product.depth_imperial?.toFixed(1)} in)
                        </span>
                      </dd>
                    </div>
                  )}
                </dl>
              </div>
            </section>
          )}

          <AddToCartButton productId={product.id} stockQty={product.stock_qty} />
        </div>
      </div>

      {/* Product Reviews section */}
      <ProductReviews productId={product.id} />

      {/* Related Products Section */}
      {relatedProducts.length > 0 && (
        <section className="mt-16 border-t border-gray-200 pt-10">
          <h2 className="text-2xl font-bold tracking-tight text-gray-900 mb-8">Related Products</h2>
          <div className="grid grid-cols-1 gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-4 xl:gap-x-8">
            {relatedProducts.map((p) => (
              <ProductCard key={p.id} product={p} viewMode="grid" />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}

/**
 * Dynamic Metadata for SEO.
 * Ensures search engines see the correct title and description for each product.
 */
export async function generateMetadata({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const res = await apiFetch(`/products/${id}`);
  if (!res.ok) return { title: 'Product Not Found | I Love Shopping' };
  
  const product: Product = await res.json();
  const name = product.name || 'Product Details';
  const title = `${name} | I Love Shopping`;
  const finalTitle = title.length > 59 ? `${name.slice(0, 37)}... | I Love Shopping` : title;
  
  const desc = product.description || '';
  const finalDesc = desc.length > 155 ? `${desc.slice(0, 152)}...` : desc;
  
  return {
    title: finalTitle,
    description: finalDesc,
    openGraph: {
      images: [product.images?.[0]?.url || '/mockups/placeholder-product.webp'],
    },
  };
}