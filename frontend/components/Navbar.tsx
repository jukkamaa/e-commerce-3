"use client";

import { useEffect, useState, useRef } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import api from '@/lib/api'; // Axios instance configured with token interceptors.
import { Category } from '@/types';
import { useAuth } from '@/context/AuthContext';
import SearchBar from './SearchBar';

import CartDrawer from './CartDrawer';

import { useCart } from '@/context/CartContext';

/**
 * Navbar component renders the main header navigation bar.
 * It manages:
 * - Dynamic product categories fetched from the backend.
 * - Authenticated user account greeting and navigation.
 * - Logout trigger mapping.
 * - Search bar input integration.
 */
export default function Navbar() {
    const { user, logout, isLoading } = useAuth(); // Retrieve global auth state.
    const { cart, setIsDrawerOpen } = useCart(); // Retrieve global cart state.
    const [categories, setCategories] = useState<Category[]>([]); // Categories array state.
    const [isDropdownOpen, setIsDropdownOpen] = useState(false);
    const dropdownRef = useRef<HTMLDivElement>(null);
    const router = useRouter();

    const cartCount = cart?.items ? cart.items.reduce((sum, item) => sum + item.qty, 0) : 0;

    // Close dropdown on click outside
    useEffect(() => {
        const handleClickOutside = (event: MouseEvent) => {
            if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
                setIsDropdownOpen(false);
            }
        };
        document.addEventListener('mousedown', handleClickOutside);
        return () => {
            document.removeEventListener('mousedown', handleClickOutside);
        };
    }, []);

    // Fetch navigation categories on mount
    useEffect(() => {
        const fetchCategories = async () => {
            try {
                // Fetch categories using Axios instance (uses base URL and logs tracing spans).
                const res = await api.get('/categories');
                // The API wraps items inside a JSON object: { items: [...] }.
                setCategories(res.data.items || []);
            } catch (error) {
                console.error("Failed to fetch categories:", error);
            }
        };
        fetchCategories();
    }, []);

    /**
     * handleLogout calls the AuthContext logout handler to clear tokens and cookies,
     * and redirects the browser back to the landing page.
     */
    const handleLogout = async () => {
        await logout();
        router.push('/');
    };

    return (
        <>
            <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">

                    {/* DESKTOP LAYOUT (visible on screens >= 768px) */}
                    <div className="hidden md:flex justify-between h-16 items-center">
                        {/* Logo */}
                        <div className="flex-shrink-0 flex items-center">
                            <Link href="/" className="text-2xl font-bold text-blue-600">
                                E-SHOP
                            </Link>
                        </div>

                        {/* Autocomplete Search Bar in the middle */}
                        <div className="flex-1 max-w-md mx-8">
                            <SearchBar />
                        </div>

                        {/* Horizontal Category Navigation Links */}
                        <div className="flex space-x-8">
                            <Link
                                href="/products"
                                className="text-gray-900 inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-blue-500 text-sm font-medium"
                            >
                                All Products
                            </Link>
                            {categories.map((category) => (
                                <Link
                                    key={category.id}
                                    href={`/products?category_id=${category.id}`}
                                    className="text-gray-500 hover:text-gray-900 inline-flex items-center px-1 pt-1 border-b-2 border-transparent hover:border-blue-500 text-sm font-medium"
                                >
                                    {category.name}
                                </Link>
                            ))}
                        </div>

                        {/* User profile controls & session indicators */}
                        <div className="flex items-center space-x-4 ml-6">
                            {isLoading ? (
                                <span className="text-sm text-gray-400">...</span>
                            ) : user ? (
                                <div className="flex items-center space-x-3">
                                    <Link href="/account" className="text-sm font-medium text-gray-755 hover:text-blue-650 transition-colors">
                                        Hi, {user.email ? user.email.split('@')[0] : 'User'}
                                    </Link>
                                    <span className="text-gray-300 text-xs">|</span>
                                    <Link href="/account" className="text-sm font-medium text-gray-500 hover:text-blue-600 transition-colors">
                                        Account
                                    </Link>
                                    {user.role === 'admin' && (
                                        <>
                                            <span className="text-gray-300 text-xs">|</span>
                                            <Link href="/dashboard" className="text-sm font-medium text-blue-655 hover:text-blue-600 transition-colors">
                                                Dashboard
                                            </Link>
                                        </>
                                    )}
                                    <span className="text-gray-300 text-xs">|</span>
                                    <button
                                        onClick={handleLogout}
                                        className="text-sm font-medium text-red-600 hover:text-red-500 cursor-pointer"
                                    >
                                        Logout
                                    </button>
                                </div>
                            ) : (
                                <Link href="/login" className="text-sm font-medium text-gray-700 hover:text-blue-600">
                                    Sign in
                                </Link>
                            )}

                            <div className="relative">
                                <button
                                    type="button"
                                    onClick={() => setIsDrawerOpen(true)}
                                    className="p-2 text-gray-400 hover:text-gray-600 cursor-pointer flex items-center relative focus:outline-none focus:ring-2 focus:ring-blue-500 rounded-md"
                                    aria-label="Open cart drawer"
                                >
                                    <span className="text-xl">🛒</span>
                                    {cartCount > 0 && (
                                        <span className="absolute -top-1 -right-1 bg-blue-600 text-white rounded-full text-[10px] font-bold w-5 h-5 flex items-center justify-center shadow-sm">
                                            {cartCount}
                                        </span>
                                    )}
                                </button>
                            </div>
                        </div>
                    </div>

                    {/* MOBILE LAYOUT (visible on screens < 768px) */}
                    <div className="md:hidden flex flex-col py-3 space-y-3">
                        {/* Row 1: Logo and user greeting */}
                        <div className="flex justify-between items-center">
                            <Link href="/" className="text-2xl font-bold text-blue-600">
                                E-SHOP
                            </Link>
                            {user && (
                                <span className="text-xs text-gray-500">
                                    Hi, {user.email ? user.email.split('@')[0] : 'User'}
                                </span>
                            )}
                        </div>

                        {/* Row 2: Dropdown menu, Search bar, Shopping cart on the same row */}
                        <div className="flex items-center space-x-2">
                            {/* Dropdown button & list (Menu/Categories button) */}
                            <div ref={dropdownRef} className="relative flex-shrink-0">
                                <button
                                    onClick={() => setIsDropdownOpen(!isDropdownOpen)}
                                    className="inline-flex items-center justify-center px-3 py-2 border border-gray-200 rounded-lg text-sm font-medium text-gray-755 bg-gray-50 hover:bg-gray-100 hover:text-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500 cursor-pointer shadow-sm transition"
                                    aria-expanded={isDropdownOpen}
                                    aria-haspopup="true"
                                >
                                    <span>Menu</span>
                                    <svg
                                        className={`ml-1 h-4 w-4 text-gray-500 transition-transform duration-200 ${isDropdownOpen ? 'rotate-180' : ''}`}
                                        xmlns="http://www.w3.org/2000/svg"
                                        viewBox="0 0 20 20"
                                        fill="currentColor"
                                        aria-hidden="true"
                                    >
                                        <path fillRule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clipRule="evenodd" />
                                    </svg>
                                </button>

                                {isDropdownOpen && (
                                    <div className="absolute left-0 mt-2 w-48 rounded-lg shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-50 transition transform origin-top-left py-1">
                                        <div className="px-4 py-1.5 text-xs font-bold text-gray-400 uppercase tracking-wider border-b border-gray-100">
                                            Shop
                                        </div>
                                        <Link
                                            href="/products"
                                            onClick={() => setIsDropdownOpen(false)}
                                            className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 hover:text-gray-900 transition-colors"
                                        >
                                            All Products
                                        </Link>
                                        {categories.map((category) => (
                                            <Link
                                                key={category.id}
                                                href={`/products?category_id=${category.id}`}
                                                onClick={() => setIsDropdownOpen(false)}
                                                className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 hover:text-gray-900 transition-colors"
                                            >
                                                {category.name}
                                            </Link>
                                        ))}

                                        <div className="px-4 py-1.5 mt-1 text-xs font-bold text-gray-400 uppercase tracking-wider border-t border-b border-gray-100">
                                            Account
                                        </div>
                                        {isLoading ? (
                                            <div className="px-4 py-2 text-sm text-gray-400">Loading...</div>
                                        ) : user ? (
                                            <>
                                                <Link
                                                    href="/account"
                                                    onClick={() => setIsDropdownOpen(false)}
                                                    className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 hover:text-gray-900 transition-colors"
                                                >
                                                    Profile Settings
                                                </Link>
                                                {user.role === 'admin' && (
                                                    <Link
                                                        href="/dashboard"
                                                        onClick={() => setIsDropdownOpen(false)}
                                                        className="block px-4 py-2 text-sm text-blue-650 font-medium hover:bg-gray-100 transition-colors"
                                                    >
                                                        Admin Dashboard
                                                    </Link>
                                                )}
                                                <button
                                                    onClick={() => {
                                                        setIsDropdownOpen(false);
                                                        handleLogout();
                                                    }}
                                                    className="w-full text-left block px-4 py-2 text-sm text-red-650 hover:bg-gray-100 hover:text-red-750 transition-colors font-medium cursor-pointer"
                                                >
                                                    Logout
                                                </button>
                                            </>
                                        ) : (
                                            <Link
                                                href="/login"
                                                onClick={() => setIsDropdownOpen(false)}
                                                className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 hover:text-gray-900 transition-colors"
                                            >
                                                Sign in
                                            </Link>
                                        )}
                                    </div>
                                )}
                            </div>

                            {/* Search bar */}
                            <div className="flex-1 min-w-0">
                                <SearchBar />
                            </div>

                            {/* Shopping cart */}
                            <div className="relative flex-shrink-0">
                                <button
                                    type="button"
                                    onClick={() => setIsDrawerOpen(true)}
                                    className="p-2 text-gray-400 hover:text-gray-600 cursor-pointer flex items-center relative focus:outline-none focus:ring-2 focus:ring-blue-500 rounded-lg transition"
                                    aria-label="Open cart drawer"
                                >
                                    <span className="text-xl">🛒</span>
                                    {cartCount > 0 && (
                                        <span className="absolute -top-0.5 -right-0.5 bg-blue-600 text-white rounded-full text-[10px] font-bold w-5 h-5 flex items-center justify-center shadow-sm">
                                            {cartCount}
                                        </span>
                                    )}
                                </button>
                            </div>
                        </div>

                    </div>

                </div>
            </nav>
            <CartDrawer />
        </>
    );
}