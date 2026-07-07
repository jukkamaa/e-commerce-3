import ProductCard from './ProductCard';
import { Product } from '@/types';

interface ProductGridProps {
  products: Product[];
  viewMode?: 'grid' | 'list';
}

export default function ProductGrid({ products, viewMode = 'grid' }: ProductGridProps) {
  // Handle empty state within the grid component for better encapsulation
  if (products.length === 0) {
    return (
      <div className="text-center py-20 text-gray-500 font-semibold">
        No products found matching your criteria.
      </div>
    );
  }

  return (
    <div
      className={
        viewMode === 'list'
          ? 'flex flex-col gap-6'
          : 'grid grid-cols-1 gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-4 xl:gap-x-8'
      }
    >
      {products.map((product) => (
        <ProductCard key={product.id} product={product} viewMode={viewMode} />
      ))}
    </div>
  );
}