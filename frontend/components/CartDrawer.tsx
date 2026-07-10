'use client';

import { useCart } from '@/context/CartContext';
import Link from 'next/link';
import { useEffect, useRef } from 'react';
import Image from 'next/image';

export default function CartDrawer() {
  const { cart, isDrawerOpen, setIsDrawerOpen, updateItem, removeItem } = useCart();
  const drawerRef = useRef<HTMLDivElement>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);

  const items = cart?.items || [];
  const totalPrice = parseFloat(cart?.total_price || '0.00');

  // Accessibility: Focus trap/restore and close on Escape key press
  useEffect(() => {
    if (!isDrawerOpen) return;

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setIsDrawerOpen(false);
      }
    };

    document.addEventListener('keydown', handleKeyDown);
    // Focus the close button when the drawer opens
    closeButtonRef.current?.focus();

    // Prevent body scroll when drawer is open
    document.body.style.overflow = 'hidden';

    return () => {
      document.removeEventListener('keydown', handleKeyDown);
      document.body.style.overflow = '';
    };
  }, [isDrawerOpen, setIsDrawerOpen]);

  const handleQuantityChange = async (itemId: string, currentQty: number, change: number) => {
    const newQty = currentQty + change;
    if (newQty <= 0) {
      await removeItem(itemId);
    } else {
      try {
        await updateItem(itemId, newQty);
      } catch (err: any) {
        alert(err.response?.data?.error || 'Cannot update quantity. Check stock availability.');
      }
    }
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="cart-drawer-title"
      className={`fixed inset-0 z-50 overflow-hidden transition-opacity duration-300 ${
        isDrawerOpen ? 'opacity-100 pointer-events-auto' : 'opacity-0 pointer-events-none'
      }`}
    >
      {/* Backdrop overlay */}
      <div
        className="absolute inset-0 bg-black/60 backdrop-blur-xs transition-opacity duration-300"
        onClick={() => setIsDrawerOpen(false)}
        aria-hidden="true"
      />

      {/* Slide-in container */}
      <div className="absolute inset-y-0 right-0 max-w-full flex pl-10">
        <div
          ref={drawerRef}
          className={`w-screen max-w-md bg-white shadow-2xl flex flex-col transform transition-transform duration-300 ease-in-out ${
            isDrawerOpen ? 'translate-x-0' : 'translate-x-full'
          }`}
        >
          {/* Header */}
          <div className="px-6 py-5 border-b border-gray-150 flex items-center justify-between">
            <h2 id="cart-drawer-title" className="text-lg font-bold text-gray-900 flex items-center">
              <span>Your Shopping Drawer</span>
              <span className="ml-2 bg-blue-100 text-blue-800 text-xs font-semibold px-2 py-0.5 rounded-full">
                {items.reduce((sum, item) => sum + item.qty, 0)}
              </span>
            </h2>
            <button
              ref={closeButtonRef}
              onClick={() => setIsDrawerOpen(false)}
              className="text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500 rounded-md p-1"
              aria-label="Close cart drawer"
            >
              <span className="text-xl">✕</span>
            </button>
          </div>

          {/* Cart items list */}
          <div className="flex-1 overflow-y-auto p-6 space-y-6">
            {items.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-center text-gray-500 space-y-4">
                <span className="text-5xl">🛒</span>
                <p className="font-semibold text-gray-900">Your basket is currently empty.</p>
                <p className="text-xs text-gray-400 max-w-xs">
                  Fill it with our premium summer collection, device accessories and items.
                </p>
                <button
                  onClick={() => setIsDrawerOpen(false)}
                  className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2 px-5 rounded-md transition shadow-xs"
                >
                  Continue Browsing
                </button>
              </div>
            ) : (
              <div className="divide-y divide-gray-100 space-y-4">
                {items.map((item) => {
                  const formattedPrice = new Intl.NumberFormat('fi-FI', {
                    style: 'currency',
                    currency: 'EUR',
                  }).format(parseFloat(item.unit_price));

                  return (
                    <div key={item.id} className="pt-4 first:pt-0 flex items-start space-x-4">
                      <div className="w-16 h-16 bg-gray-100 rounded-lg overflow-hidden flex-shrink-0 border border-gray-150 relative">
                        <Image
                          src={item.thumbnail_url || '/mockups/placeholder-product.webp'}
                          alt={item.product_name || 'Product image'}
                          fill
                          sizes="64px"
                          className="object-cover"
                        />
                      </div>
                      <div className="flex-1 min-w-0">
                        <h4 className="text-sm font-bold text-gray-900 truncate">
                          {item.product_name}
                        </h4>
                        <p className="text-xs text-gray-500 font-medium mt-0.5">{formattedPrice} each</p>

                        <div className="flex items-center justify-between mt-3">
                          {/* Quantity adjustments */}
                          <div className="flex items-center border border-gray-200 rounded-md bg-gray-50 overflow-hidden">
                            <button
                              onClick={() => handleQuantityChange(item.id, item.qty, -1)}
                              className="px-2 py-0.5 text-xs text-gray-600 hover:bg-gray-150 transition-colors font-bold"
                              aria-label={`Decrease quantity of ${item.product_name}`}
                            >
                              -
                            </button>
                            <span className="px-3 py-0.5 text-xs font-semibold text-gray-800 bg-white border-x border-gray-200 min-w-[24px] text-center">
                              {item.qty}
                            </span>
                            <button
                              onClick={() => handleQuantityChange(item.id, item.qty, 1)}
                              className="px-2 py-0.5 text-xs text-gray-600 hover:bg-gray-150 transition-colors font-bold"
                              aria-label={`Increase quantity of ${item.product_name}`}
                            >
                              +
                            </button>
                          </div>

                          <button
                            onClick={() => removeItem(item.id)}
                            className="text-xs text-red-500 hover:text-red-700 font-medium transition"
                            aria-label={`Remove ${item.product_name} from cart`}
                          >
                            Remove
                          </button>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Footer controls */}
          {items.length > 0 && (
            <div className="border-t border-gray-150 p-6 bg-gray-50/50 space-y-4">
              <div className="flex justify-between items-center text-sm font-semibold text-gray-900">
                <span>Estimated Subtotal</span>
                <span className="text-lg font-extrabold text-blue-600">
                  {new Intl.NumberFormat('fi-FI', {
                    style: 'currency',
                    currency: 'EUR',
                  }).format(totalPrice)}
                </span>
              </div>
              <p className="text-2xs text-gray-400">Shipping, delivery rates, and taxes calculated during checkout.</p>

              <div className="grid grid-cols-2 gap-3 pt-2">
                <Link
                  href="/cart"
                  onClick={() => setIsDrawerOpen(false)}
                  className="w-full text-center bg-white border border-gray-300 text-gray-700 font-bold py-2.5 px-4 rounded-lg text-xs hover:bg-gray-50 transition shadow-2xs"
                >
                  View Full Cart
                </Link>
                <Link
                  href="/checkout"
                  onClick={() => setIsDrawerOpen(false)}
                  className="w-full text-center bg-blue-600 hover:bg-blue-700 text-white font-bold py-2.5 px-4 rounded-lg text-xs transition shadow-md"
                >
                  To Checkout
                </Link>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
