'use client';

import Link from 'next/link';
import { Product } from '@/types';

interface ProductCardProps {
  product: Product;
  viewMode?: 'grid' | 'list';
}

export default function ProductCard({ product, viewMode = 'grid' }: ProductCardProps) {
  const formattedPrice = new Intl.NumberFormat('fi-FI', {
    style: 'currency',
    currency: 'EUR',
  }).format(parseFloat(product.price));

  const imageUrl = product.images?.[0]?.url;
  const imageSrc = imageUrl 
    ? (imageUrl.startsWith('http') || imageUrl.startsWith('/') ? imageUrl : `/mockups/${imageUrl}`)
    : '/mockups/placeholder-product.webp';

  if (viewMode === 'list') {
    return (
      <div className="group relative border p-5 rounded-xl hover:shadow-md transition bg-white flex flex-col sm:flex-row gap-6 items-start sm:items-center">
        {/* Product Image left */}
        <div className="w-full sm:w-48 h-48 flex-shrink-0 overflow-hidden rounded-lg bg-gray-100 border border-gray-150">
          <img
            src={imageSrc}
            alt={product.name}
            className="h-full w-full object-cover object-center group-hover:scale-102 transition-transform duration-200"
            onError={(e) => { e.currentTarget.src = '/mockups/placeholder-product.webp'; }}
          />
        </div>

        {/* Product Content right */}
        <div className="flex-1 flex flex-col justify-between h-full space-y-4">
          <div>
            <div className="flex justify-between items-start gap-4">
              <div>
                <span className="text-2xs font-bold text-blue-600 uppercase tracking-wider">{product.brand}</span>
                <h3 className="text-lg font-bold text-gray-900 mt-1 hover:text-blue-600 transition-colors">
                  <Link href={`/products/${product.id}`} className="focus:outline-none focus:underline">
                    {product.name}
                  </Link>
                </h3>
              </div>
              <span className="text-lg font-extrabold text-blue-600">{formattedPrice}</span>
            </div>

            {/* Render average customer rating score */}
            {product.avg_rating > 0 && (
              <div className="mt-2 flex items-center space-x-1 text-sm text-amber-500 font-bold">
                <span>★</span>
                <span>{product.avg_rating.toFixed(1)}</span>
                <span className="text-gray-400 font-normal">/ 5.0</span>
              </div>
            )}

            <p className="mt-3 text-xs sm:text-sm text-gray-500 line-clamp-3 leading-relaxed">
              {product.description}
            </p>
          </div>

          <div className="flex items-center justify-between pt-2">
            <Link
              href={`/products/${product.id}`}
              className="inline-flex items-center text-xs font-bold text-blue-600 hover:text-blue-500 hover:underline"
              aria-label={`View details for ${product.name}`}
            >
              View details &rarr;
            </Link>
          </div>
        </div>
      </div>
    );
  }

  // Grid layout (default)
  return (
    <div className="group relative border p-4 rounded-xl hover:shadow-md transition-shadow bg-white flex flex-col justify-between">
      <div>
        <div className="aspect-square w-full overflow-hidden rounded-lg bg-gray-100 border border-gray-150 relative">
          <img
            src={imageSrc}
            alt={product.name}
            className="h-full w-full object-cover object-center group-hover:scale-102 transition-transform duration-200"
            onError={(e) => { e.currentTarget.src = '/mockups/placeholder-product.webp'; }}
          />
        </div>

        <div className="mt-4 flex justify-between gap-4">
          <div>
            <span className="text-[10px] font-bold text-blue-600 uppercase tracking-widest">{product.brand}</span>
            <h3 className="text-sm font-bold text-gray-900 mt-0.5 group-hover:text-blue-600 transition-colors">
              <Link href={`/products/${product.id}`}>
                <span aria-hidden="true" className="absolute inset-0" />
                {product.name}
              </Link>
            </h3>
            {product.avg_rating > 0 && (
              <div className="mt-1 flex items-center text-xs text-amber-500 font-bold">
                <span>★ {product.avg_rating.toFixed(1)}</span>
              </div>
            )}
          </div>
          <span className="text-sm font-extrabold text-blue-600 whitespace-nowrap">{formattedPrice}</span>
        </div>
      </div>
    </div>
  );
}