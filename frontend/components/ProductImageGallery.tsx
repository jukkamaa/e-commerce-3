'use client';

import { useState } from 'react';
import { ProductImage } from '@/types';

interface ProductImageGalleryProps {
  images?: ProductImage[];
  name: string;
}

export default function ProductImageGallery({ images = [], name }: ProductImageGalleryProps) {
  const [activeIdx, setActiveIdx] = useState(0);

  const fallbackUrl = '/mockups/placeholder-product.webp';
  const mainImage = images.length > 0 ? images[activeIdx]?.url : fallbackUrl;
  const mainImageSrc = mainImage 
    ? (mainImage.startsWith('http') || mainImage.startsWith('/') ? mainImage : `/mockups/${mainImage}`)
    : fallbackUrl;

  return (
    <div className="flex flex-col space-y-4">
      {/* Main product display */}
      <div className="aspect-square w-full rounded-xl bg-gray-150 overflow-hidden border border-gray-200">
        <img
          src={mainImageSrc}
          alt={`Main view: ${name}`}
          className="h-full w-full object-cover object-center transition duration-300"
          onError={(e) => { e.currentTarget.src = fallbackUrl; }}
        />
      </div>

      {/* Thumbnails row */}
      {images.length > 1 && (
        <div className="flex items-center space-x-3 overflow-x-auto py-2" role="list" aria-label="Product thumbnails">
          {images.map((img, idx) => {
            const isSelected = idx === activeIdx;
            const imgUrl = img.url;
            const imgSrc = imgUrl 
              ? (imgUrl.startsWith('http') || imgUrl.startsWith('/') ? imgUrl : `/mockups/${imgUrl}`)
              : fallbackUrl;

            return (
              <button
                key={img.id || idx}
                type="button"
                onClick={() => setActiveIdx(idx)}
                className={`w-16 h-16 rounded-md overflow-hidden bg-gray-100 border-2 transition focus:outline-none focus:ring-2 focus:ring-blue-500 flex-shrink-0 ${
                  isSelected ? 'border-blue-600 ring-2 ring-blue-100' : 'border-gray-200 hover:border-gray-400'
                }`}
                aria-label={`Show view ${idx + 1} of ${name}`}
                aria-current={isSelected ? 'true' : undefined}
                role="listitem"
              >
                <img
                  src={imgSrc}
                  alt={`Thumbnail ${idx + 1} of ${name}`}
                  className="w-full h-full object-cover"
                  onError={(e) => { e.currentTarget.src = fallbackUrl; }}
                />
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
