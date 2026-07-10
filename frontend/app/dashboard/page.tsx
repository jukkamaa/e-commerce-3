'use client';

import { useEffect, useState, useRef } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import api from '@/lib/api';
import { Product, Category, Order, Review, User as FrontendUser } from '@/types';

type Tab = 'products' | 'upload' | 'orders' | 'users' | 'reviews' | 'shipping';

export default function DashboardPage() {
  const { user, isLoading: authLoading } = useAuth();
  const [activeTab, setActiveTab] = useState<Tab>('products');
  const router = useRouter();

  // Common UI State
  const [loading, setLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');
  const [successMsg, setSuccessMsg] = useState('');

  // Data States
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [users, setUsers] = useState<FrontendUser[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);

  // Shipping Method interface & State
  interface ShippingMethod {
    id?: string;
    name: string;
    price: string;
    estimated_days: number;
    active: boolean;
  }
  const [shippingMethods, setShippingMethods] = useState<ShippingMethod[]>([]);
  const [editingShippingMethod, setEditingShippingMethod] = useState<ShippingMethod | null>(null);
  const [shippingForm, setShippingForm] = useState<ShippingMethod>({
    name: '',
    price: '0.00',
    estimated_days: 1,
    active: true,
  });
  const [showShippingModal, setShowShippingModal] = useState(false);

  // Product Form State
  const [showProductModal, setShowProductModal] = useState(false);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [productForm, setProductForm] = useState({
    name: '',
    description: '',
    price: '',
    stock_qty: 0,
    category_id: '',
    brand: '',
    weight_metric: 0.5,
    width_metric: 10,
    height_metric: 10,
    depth_metric: 10,
  });

  // User Form State
  const [showUserModal, setShowUserModal] = useState(false);
  const [editingUser, setEditingUser] = useState<FrontendUser | null>(null);
  const [userForm, setUserForm] = useState({
    email: '',
    role: '',
    is_locked: false,
  });

  // Bulk Upload State
  const [dragOver, setDragOver] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const adminUser = user && user.role === 'admin' ? user : null;

  // Authenticate user is admin
  useEffect(() => {
    if (authLoading) return;

    if (!user) {
      router.replace('/login');
      return;
    }

    if (user.role !== 'admin') {
      setLoading(false);
      return;
    }

    setLoading(false);
    // Load initial tab data
    fetchProducts();
    fetchCategories();
  }, [user, authLoading, router]);

  // Tab switcher calls
  useEffect(() => {
    if (authLoading || !adminUser) return;
    setErrorMsg('');
    setSuccessMsg('');

    if (activeTab === 'products') {
      fetchProducts();
    } else if (activeTab === 'orders') {
      fetchOrders();
    } else if (activeTab === 'users') {
      fetchUsers();
    } else if (activeTab === 'reviews') {
      fetchReviews();
    } else if (activeTab === 'shipping') {
      fetchShippingMethods();
    }
  }, [activeTab, adminUser]);

  // Fetch functions
  const fetchProducts = async () => {
    try {
      const { data } = await api.get('/products?limit=100');
      setProducts(data.items || []);
    } catch (err: any) {
      setErrorMsg('Failed to fetch products: ' + (err.response?.data?.error || err.message));
    }
  };

  const fetchCategories = async () => {
    try {
      const { data } = await api.get('/categories');
      setCategories(data.items || []);
    } catch (err) {
      console.warn("Failed to load categories", err);
    }
  };

  const fetchOrders = async () => {
    try {
      const { data } = await api.get('/admin/orders');
      setOrders(data || []);
    } catch (err: any) {
      setErrorMsg('Failed to fetch orders: ' + (err.response?.data?.error || err.message));
    }
  };

  const fetchUsers = async () => {
    try {
      const { data } = await api.get('/admin/users');
      setUsers(data || []);
    } catch (err: any) {
      setErrorMsg('Failed to fetch users list: ' + (err.response?.data?.error || err.message));
    }
  };

  const fetchReviews = async () => {
    try {
      const { data } = await api.get('/admin/reviews');
      setReviews(data || []);
    } catch (err: any) {
      setErrorMsg('Failed to fetch reviews: ' + (err.response?.data?.error || err.message));
    }
  };

  const fetchShippingMethods = async () => {
    try {
      const { data } = await api.get('/admin/shipping-methods');
      setShippingMethods(data || []);
    } catch (err: any) {
      setErrorMsg('Failed to fetch shipping methods: ' + (err.response?.data?.error || err.message));
    }
  };

  // Products CRUD actions
  const handleOpenAddProduct = () => {
    setEditingProduct(null);
    setProductForm({
      name: '',
      description: '',
      price: '',
      stock_qty: 10,
      category_id: categories[0]?.id || '',
      brand: '',
      weight_metric: 0.5,
      width_metric: 10,
      height_metric: 10,
      depth_metric: 10,
    });
    setShowProductModal(true);
  };

  const handleOpenEditProduct = (p: Product) => {
    setEditingProduct(p);
    setProductForm({
      name: p.name,
      description: p.description,
      price: p.price,
      stock_qty: p.stock_qty,
      category_id: p.category_id || '',
      brand: p.brand,
      weight_metric: p.weight_metric || 0.5,
      width_metric: p.width_metric || 10,
      height_metric: p.height_metric || 10,
      depth_metric: p.depth_metric || 10,
    });
    setShowProductModal(true);
  };

  const handleSaveProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    setSuccessMsg('');

    const payload = {
      name: productForm.name,
      description: productForm.description,
      price: productForm.price,
      stock_qty: Number(productForm.stock_qty),
      category_id: productForm.category_id || undefined,
      brand: productForm.brand,
      weight_metric: Number(productForm.weight_metric),
      width_metric: Number(productForm.width_metric),
      height_metric: Number(productForm.height_metric),
      depth_metric: Number(productForm.depth_metric),
    };

    try {
      if (editingProduct) {
        await api.put(`/admin/products/${editingProduct.id}`, payload);
        setSuccessMsg(`Product "${payload.name}" updated successfully.`);
      } else {
        await api.post('/admin/products', payload);
        setSuccessMsg(`Product "${payload.name}" created successfully.`);
      }
      setShowProductModal(false);
      fetchProducts();
    } catch (err: any) {
      setErrorMsg(err.response?.data?.error || 'Failed to save product.');
    }
  };

  const handleDeleteProduct = async (id: string, name: string) => {
    if (!confirm(`Are you sure you want to delete product "${name}"?`)) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.delete(`/admin/products/${id}`);
      setSuccessMsg(`Product "${name}" deleted.`);
      fetchProducts();
    } catch (err: any) {
      setErrorMsg(err.response?.data?.error || 'Failed to delete product.');
    }
  };

  // Bulk Upload actions
  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(true);
  };

  const handleDragLeave = () => {
    setDragOver(false);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      setSelectedFile(e.dataTransfer.files[0]);
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setSelectedFile(e.target.files[0]);
    }
  };

  const handleUpload = async () => {
    if (!selectedFile) return;
    setUploading(true);
    setErrorMsg('');
    setSuccessMsg('');

    const formData = new FormData();
    formData.append('file', selectedFile);

    try {
      await api.post('/admin/products/upload', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      });
      setSuccessMsg('Bulk products upload completed successfully.');
      setSelectedFile(null);
    } catch (err: any) {
      setErrorMsg('Upload failed: ' + (err.response?.data?.error || err.message));
    } finally {
      setUploading(false);
    }
  };

  // Orders Actions
  const handleStatusChange = async (orderId: string, newStatus: string) => {
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.patch(`/admin/orders/${orderId}/status`, { status: newStatus });
      setSuccessMsg(`Order status changed to ${newStatus}.`);
      fetchOrders();
    } catch (err: any) {
      setErrorMsg('Failed to update status: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleRefund = async (orderId: string) => {
    if (!confirm('Refund this order? This action will reverse stripe payments.')) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.post(`/admin/orders/${orderId}/refund`);
      setSuccessMsg('Refund request processed successfully.');
      fetchOrders();
    } catch (err: any) {
      setErrorMsg('Failed to refund order: ' + (err.response?.data?.error || err.message));
    }
  };

  // User Role actions
	const handleRoleChange = async (userId: string, currentRole: string) => {
    const nextRole = currentRole === 'admin' ? 'user' : 'admin';
    if (!confirm(`Switch this user role to ${nextRole}?`)) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.patch(`/admin/users/${userId}/role`, { role: nextRole });
      setSuccessMsg('User authorization role updated.');
      fetchUsers();
    } catch (err: any) {
      setErrorMsg('Failed to adjust user role: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleEditUserClick = (u: FrontendUser) => {
    setEditingUser(u);
    setUserForm({
      email: u.email,
      role: u.role,
      is_locked: !!u.is_locked,
    });
    setShowUserModal(true);
  };

  const handleUserFormSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editingUser) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.put(`/admin/users/${editingUser.id}`, userForm);
      setSuccessMsg('User details updated successfully.');
      setShowUserModal(false);
      setEditingUser(null);
      fetchUsers();
    } catch (err: any) {
      setErrorMsg('Failed to update user details: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleDeleteUserClick = async (userId: string, email: string) => {
    if (user && user.id === userId) {
      alert("Self-protection check: You cannot delete your own admin account.");
      return;
    }
    if (!confirm(`Are you absolutely sure you want to permanently delete user "${email}"?\nThis action cannot be undone and will purge their account.`)) {
      return;
    }
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.delete(`/admin/users/${userId}`);
      setSuccessMsg('User account permanently deleted.');
      fetchUsers();
    } catch (err: any) {
      setErrorMsg('Failed to delete user: ' + (err.response?.data?.error || err.message));
    }
  };


  // Review Moderation actions
  const handleToggleReviewHide = async (r: Review) => {
    setErrorMsg('');
    setSuccessMsg('');
    const shouldHide = !(r as any).is_hidden;
    const url = `/admin/reviews/${r.id}/${shouldHide ? 'hide' : 'show'}`;
    
    try {
      await api.patch(url);
      setSuccessMsg(`Review was successfully ${shouldHide ? 'hidden' : 'approved for display'}.`);
      fetchReviews();
    } catch (err: any) {
      setErrorMsg('Failed to moderate review: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleDeleteReview = async (id: string) => {
    if (!confirm("Are you sure you want to permanently delete this review?")) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.delete(`/admin/reviews/${id}`);
      setSuccessMsg("Review permanently deleted.");
      fetchReviews();
    } catch (err: any) {
      setErrorMsg('Failed to delete review: ' + (err.response?.data?.error || err.message));
    }
  };

  // Shipping Methods CRUD actions
  const handleOpenAddShippingMethod = () => {
    setEditingShippingMethod(null);
    setShippingForm({
      name: '',
      price: '0.00',
      estimated_days: 3,
      active: true,
    });
    setShowShippingModal(true);
  };

  const handleOpenEditShippingMethod = (sm: ShippingMethod) => {
    setEditingShippingMethod(sm);
    setShippingForm({
      name: sm.name,
      price: sm.price,
      estimated_days: sm.estimated_days,
      active: sm.active,
    });
    setShowShippingModal(true);
  };

  const handleSaveShippingMethod = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    setSuccessMsg('');

    const payload = {
      name: shippingForm.name,
      price: shippingForm.price,
      estimated_days: Number(shippingForm.estimated_days),
      active: shippingForm.active,
    };

    try {
      if (editingShippingMethod) {
        await api.put(`/admin/shipping-methods/${editingShippingMethod.id}`, payload);
        setSuccessMsg("Shipping method updated successfully!");
      } else {
        await api.post('/admin/shipping-methods', payload);
        setSuccessMsg("Shipping method created successfully!");
      }
      setShowShippingModal(false);
      fetchShippingMethods();
    } catch (err: any) {
      setErrorMsg('Failed to save shipping method: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleDeleteShippingMethod = async (id: string, name: string) => {
    if (!confirm(`Are you sure you want to permanently delete the shipping method "${name}"?`)) return;
    setErrorMsg('');
    setSuccessMsg('');
    try {
      await api.delete(`/admin/shipping-methods/${id}`);
      setSuccessMsg("Shipping method deleted successfully.");
      fetchShippingMethods();
    } catch (err: any) {
      setErrorMsg('Failed to delete shipping method: ' + (err.response?.data?.error || err.message));
    }
  };

  // Guard loading states
  if (loading) {
    return <div className="p-8 text-center text-sm font-semibold text-gray-500">Loading admin credentials...</div>;
  }

  // Secure Role guard
  if (!adminUser) {
    return (
      <div className="max-w-md mx-auto my-20 p-8 bg-white border border-red-200 rounded-xl text-center shadow-xs">
        <span className="text-4xl">🛑</span>
        <h1 className="text-lg font-bold text-gray-900 mt-4">Access Denied</h1>
        <p className="text-xs text-gray-500 mt-2">You need administrative authorizations to enter this dashboard.</p>
        <button
          onClick={() => router.replace('/')}
          className="mt-6 bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2 px-6 rounded-lg transition"
        >
          Return Home
        </button>
      </div>
    );
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-10">
      <div className="flex flex-col md:flex-row gap-8">
        
        {/* Navigation Sidebar */}
        <aside className="w-full md:w-64 flex-shrink-0 bg-white border border-gray-200 rounded-xl p-5 shadow-2xs self-start space-y-6">
          <div>
            <h1 className="text-sm font-bold text-gray-500 uppercase tracking-widest">Admin Dashboard</h1>
            <p className="text-xs text-gray-400 mt-1 truncate">{adminUser.email}</p>
          </div>

          <nav className="flex flex-col space-y-1.5" aria-label="Admin tabs select">
            {[
              { id: 'products', label: '📦 Products Catalog', desc: 'Manage catalog inventory' },
              { id: 'upload', label: '📥 Bulk Upload', desc: 'CSV & JSON files importer' },
              { id: 'orders', label: '🧾 Orders Manager', desc: 'Track sales & handle refunds' },
              { id: 'users', label: '👥 User Roles', desc: 'Modify RBAC access layers' },
              { id: 'reviews', label: '💬 Moderation', desc: 'Filter customer ratings' },
              { id: 'shipping', label: '🚚 Shipping Methods', desc: 'Manage delivery rates & options' },
            ].map((t) => (
              <button
                key={t.id}
                onClick={() => setActiveTab(t.id as Tab)}
                className={`w-full text-left px-4 py-3 rounded-lg transition flex flex-col focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                  activeTab === t.id
                    ? 'bg-blue-600 text-white shadow-xs'
                    : 'text-gray-700 hover:bg-gray-50 hover:text-gray-950'
                }`}
                aria-current={activeTab === t.id ? 'page' : undefined}
              >
                <span className="text-xs font-bold">{t.label}</span>
                <span className={`text-[10px] mt-0.5 ${activeTab === t.id ? 'text-blue-100' : 'text-gray-400'}`}>
                  {t.desc}
                </span>
              </button>
            ))}
          </nav>
        </aside>

        {/* Dashboard Panels */}
        <main className="flex-1 bg-white border border-gray-200 rounded-xl p-6 sm:p-8 shadow-2xs min-h-[500px]">
          
          {/* Success / Error Banners */}
          {errorMsg && (
            <div className="mb-6 p-4 bg-red-50 border border-red-200 text-red-800 text-xs font-semibold rounded-lg" role="alert">
              ⚠️ {errorMsg}
            </div>
          )}
          {successMsg && (
            <div className="mb-6 p-4 bg-green-50 border border-green-200 text-green-800 text-xs font-semibold rounded-lg" role="alert">
              ✓ {successMsg}
            </div>
          )}

          {/* TAB 1: PRODUCTS CRUD PANEL */}
          {activeTab === 'products' && (
            <div className="space-y-6">
              <div className="flex justify-between items-center">
                <div>
                  <h2 className="text-xl font-extrabold text-gray-900">Products Inventory</h2>
                  <p className="text-xs text-gray-500 mt-1">Total listed items: {products.length}</p>
                </div>
                <button
                  onClick={handleOpenAddProduct}
                  className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2.5 px-4 rounded-lg transition shadow-2xs"
                >
                  + Add Product
                </button>
              </div>

              <div className="overflow-x-auto border border-gray-150 rounded-lg">
                <table className="min-w-full divide-y divide-gray-200 text-left text-xs text-gray-700">
                  <thead className="bg-gray-50 font-bold text-gray-900 uppercase tracking-wider">
                    <tr>
                      <th className="px-6 py-3.5">Brand & Name</th>
                      <th className="px-6 py-3.5 text-right">Price</th>
                      <th className="px-6 py-3.5 text-center">Stock</th>
                      <th className="px-6 py-3.5">Category</th>
                      <th className="px-6 py-3.5 text-center">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200 bg-white">
                    {products.map((p) => {
                      const catName = categories.find((c) => c.id === p.category_id)?.name || 'Unassigned';
                      return (
                        <tr key={p.id} className="hover:bg-gray-50/50">
                          <td className="px-6 py-4">
                            <span className="text-[10px] font-bold text-blue-600 block uppercase">{p.brand}</span>
                            <span className="font-semibold text-gray-900 text-sm mt-0.5 block">{p.name}</span>
                          </td>
                          <td className="px-6 py-4 text-right font-extrabold text-gray-900">
                            {new Intl.NumberFormat('fi-FI', { style: 'currency', currency: 'EUR' }).format(parseFloat(p.price))}
                          </td>
                          <td className="px-6 py-4 text-center">
                            <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                              p.stock_qty <= 0 ? 'bg-red-100 text-red-800' : 'bg-green-100 text-green-800'
                            }`}>
                              {p.stock_qty} pcs
                            </span>
                          </td>
                          <td className="px-6 py-4 text-gray-500 font-medium">{catName}</td>
                          <td className="px-6 py-4 text-center space-x-2">
                            <button
                              onClick={() => handleOpenEditProduct(p)}
                              className="text-blue-600 hover:text-blue-800 font-bold focus:underline"
                            >
                              Edit
                            </button>
                            <button
                              onClick={() => handleDeleteProduct(p.id, p.name)}
                              className="text-red-600 hover:text-red-800 font-bold focus:underline"
                            >
                              Delete
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* TAB 2: BULK PRODUCTS UPLOADER */}
          {activeTab === 'upload' && (
            <div className="space-y-6">
              <div>
                <h2 className="text-xl font-extrabold text-gray-900 font-sans">Bulk Import Dropper</h2>
                <p className="text-xs text-gray-500 mt-1">
                  Upload multiple catalog items simultaneously using structured CSV or JSON document imports.
                </p>
              </div>

              {/* Drag-and-drop droppable container */}
              <div
                onDragOver={handleDragOver}
                onDragLeave={handleDragLeave}
                onDrop={handleDrop}
                onClick={() => fileInputRef.current?.click()}
                className={`border-2 border-dashed rounded-2xl p-12 text-center cursor-pointer transition ${
                  dragOver ? 'border-blue-500 bg-blue-50/50' : 'border-gray-300 hover:border-gray-400 bg-gray-50/20'
                }`}
                role="button"
                aria-label="Dropzone file dropper"
              >
                <input
                  type="file"
                  ref={fileInputRef}
                  onChange={handleFileChange}
                  accept=".csv,.json"
                  className="hidden"
                />
                <span className="text-5xl block mb-4" aria-hidden="true">🗂️</span>
                <p className="text-sm font-bold text-gray-800">
                  {selectedFile ? selectedFile.name : 'Drag & Drop CSV/JSON File Here'}
                </p>
                <p className="text-xs text-gray-400 mt-1.5">
                  or click this box to search files on your local device (max 10MB)
                </p>
              </div>

              {selectedFile && (
                <div className="flex justify-end pt-2">
                  <button
                    onClick={handleUpload}
                    disabled={uploading}
                    className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2.5 px-6 rounded-lg shadow-xs disabled:opacity-50 transition"
                  >
                    {uploading ? 'Processing data...' : 'Process File'}
                  </button>
                </div>
              )}
            </div>
          )}

          {/* TAB 3: ORDERS MANAGEMENT */}
          {activeTab === 'orders' && (
            <div className="space-y-6">
              <div>
                <h2 className="text-xl font-extrabold text-gray-900">Orders Manager</h2>
                <p className="text-xs text-gray-500 mt-1">Track orders processing pipeline and initiate payment refunds.</p>
              </div>

              <div className="overflow-x-auto border border-gray-150 rounded-lg">
                <table className="min-w-full divide-y divide-gray-200 text-left text-xs text-gray-700">
                  <thead className="bg-gray-50 font-bold text-gray-900 uppercase tracking-wider">
                    <tr>
                      <th className="px-6 py-3.5">Order ID & Date</th>
                      <th className="px-6 py-3.5">Customer Email</th>
                      <th className="px-6 py-3.5 text-right">Total Price</th>
                      <th className="px-6 py-3.5 text-center">Status</th>
                      <th className="px-6 py-3.5 text-center">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200 bg-white">
                    {orders.map((o) => {
                      const isRefunded = o.status === 'REFUNDED';
                      return (
                        <tr key={o.id} className="hover:bg-gray-50/50">
                          <td className="px-6 py-4">
                            <span className="font-semibold text-gray-900 block truncate max-w-[120px]">{o.id}</span>
                            <span className="text-[10px] text-gray-400 mt-0.5 block">
                              {new Date(o.created_at).toLocaleDateString('fi-FI')}
                            </span>
                          </td>
                          <td className="px-6 py-4 text-gray-950 font-medium">{o.email}</td>
                          <td className="px-6 py-4 text-right font-extrabold text-gray-900">
                            {new Intl.NumberFormat('fi-FI', { style: 'currency', currency: 'EUR' }).format(parseFloat(o.grand_total))}
                          </td>
                          <td className="px-6 py-4 text-center">
                            <select
                              value={o.status}
                              onChange={(e) => handleStatusChange(o.id, e.target.value)}
                              disabled={isRefunded}
                              className={`rounded-md border-gray-300 py-1 px-2 text-2xs font-bold focus:ring-blue-500 focus:border-blue-500 bg-white ${
                                o.status === 'PAID' ? 'text-green-800' :
                                o.status === 'SHIPPED' ? 'text-indigo-800' :
                                o.status === 'DELIVERED' ? 'text-blue-800' :
                                o.status === 'REFUNDED' ? 'text-red-800 bg-red-50' : 'text-gray-700'
                              }`}
                            >
                              <option value="PENDING">PENDING</option>
                              <option value="PAID">PAID</option>
                              <option value="SHIPPED">SHIPPED</option>
                              <option value="DELIVERED">DELIVERED</option>
                              <option value="REFUNDED" disabled>REFUNDED</option>
                            </select>
                          </td>
                          <td className="px-6 py-4 text-center">
                            <button
                              onClick={() => handleRefund(o.id)}
                              disabled={isRefunded}
                              className="text-2xs font-bold text-red-500 hover:text-red-700 disabled:opacity-30 focus:underline"
                            >
                              Refund
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* TAB 4: USERS ROLE MANAGER */}
          {activeTab === 'users' && (
            <div className="space-y-6">
              <div>
                <h2 className="text-xl font-extrabold text-gray-900">User Role Administration</h2>
                <p className="text-xs text-gray-500 mt-1">Switch user authorizations layers and monitor email security states.</p>
              </div>

              <div className="overflow-x-auto border border-gray-150 rounded-lg">
                <table className="min-w-full divide-y divide-gray-200 text-left text-xs text-gray-700">
                  <thead className="bg-gray-50 font-bold text-gray-900 uppercase tracking-wider">
                    <tr>
                      <th className="px-6 py-3.5">User ID</th>
                      <th className="px-6 py-3.5">Email address</th>
                      <th className="px-6 py-3.5 text-center">Role State</th>
                      <th className="px-6 py-3.5 text-center">Security (2FA)</th>
                      <th className="px-6 py-3.5 text-center">Lock Status</th>
                      <th className="px-6 py-3.5 text-center">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200 bg-white">
                    {users.map((u) => (
                      <tr key={u.id} className="hover:bg-gray-50/50">
                        <td className="px-6 py-4 text-gray-400 font-mono truncate max-w-[120px]">{u.id}</td>
                        <td className="px-6 py-4 text-gray-900 font-semibold">{u.email}</td>
                        <td className="px-6 py-4 text-center">
                          <span className={`px-2 py-0.5 rounded-full text-[10px] font-extrabold ${
                            u.role === 'admin' ? 'bg-purple-100 text-purple-800' : 'bg-gray-100 text-gray-700'
                          }`}>
                            {u.role.toUpperCase()}
                          </span>
                        </td>
                        <td className="px-6 py-4 text-center text-gray-500 font-medium">
                          {u.totp_enabled ? '🔐 Active' : '🔓 Inactive'}
                        </td>
                        <td className="px-6 py-4 text-center">
                          <span className={`px-2 py-0.5 rounded-full text-[10px] font-extrabold ${
                            u.is_locked ? 'bg-red-100 text-red-800' : 'bg-green-100 text-green-800'
                          }`}>
                            {u.is_locked ? 'LOCKED 🚫' : 'ACTIVE ✓'}
                          </span>
                        </td>
                        <td className="px-6 py-4 text-center space-x-3">
                          {user && user.id === u.id ? (
                            <span className="text-2xs text-gray-400 font-bold italic">Self Account (Protected)</span>
                          ) : (
                            <>
                              <button
                                onClick={() => handleEditUserClick(u)}
                                className="text-xs text-blue-600 hover:text-blue-800 font-bold focus:underline cursor-pointer"
                                aria-label={`Edit settings for ${u.email}`}
                              >
                                Edit Settings
                              </button>
                              <span className="text-gray-300">|</span>
                              <button
                                onClick={() => handleDeleteUserClick(u.id, u.email)}
                                className="text-xs text-red-650 hover:text-red-800 font-bold focus:underline cursor-pointer"
                                aria-label={`Permanently delete ${u.email}`}
                              >
                                Delete
                              </button>
                            </>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* TAB 5: REVIEW MODERATION PANEL */}
          {activeTab === 'reviews' && (
            <div className="space-y-6">
              <div>
                <h2 className="text-xl font-extrabold text-gray-900">Review Moderation API</h2>
                <p className="text-xs text-gray-500 mt-1">Review customer text comments and hide malicious or inappropriate messages.</p>
              </div>

              <div className="space-y-4">
                {reviews.length === 0 ? (
                  <p className="text-center text-xs text-gray-400 py-10 font-bold">No system reviews found.</p>
                ) : (
                  reviews.map((r: any) => (
                    <div
                      key={r.id}
                      className={`p-5 rounded-xl border flex flex-col sm:flex-row justify-between items-start gap-4 transition ${
                        r.is_hidden ? 'bg-red-50/50 border-red-200' : 'bg-white border-gray-200'
                      }`}
                    >
                      <div className="space-y-1.5 flex-1 min-w-0">
                        <div className="flex items-center space-x-2.5">
                          <span className="text-amber-500 font-bold">★ {r.rating}</span>
                          <span className="text-xs text-gray-400">|</span>
                          <span className="text-xs font-bold text-gray-700 truncate">{r.user_email || 'Verified Purchaser'}</span>
                        </div>
                        <h4 className="text-sm font-bold text-gray-950 truncate">{r.title}</h4>
                        <p className="text-xs text-gray-600 leading-relaxed font-medium">{r.body}</p>
                        <div className="flex items-center space-x-3 text-[10px] text-gray-400 font-semibold mt-1">
                          <span>Community helpfulness: {r.helpful_count || 0}</span>
                          <span>•</span>
                          <Link href={`/products/${r.product_id}`} target="_blank" className="text-blue-600 hover:underline">
                            View Product Page &rarr;
                          </Link>
                        </div>
                      </div>

                      <div className="flex-shrink-0 flex items-center space-x-3 self-center">
                        {r.is_hidden && (
                          <span className="px-2 py-0.5 rounded bg-red-100 text-red-800 text-[10px] font-bold uppercase tracking-wider">
                            Hidden
                          </span>
                        )}
                        <button
                          onClick={() => handleToggleReviewHide(r)}
                          className={`text-xs font-bold py-1.5 px-3.5 rounded-lg border transition ${
                            r.is_hidden 
                              ? 'bg-white hover:bg-gray-50 text-gray-800 border-gray-300' 
                              : 'bg-red-50 hover:bg-red-100 text-red-600 border-red-200'
                          }`}
                        >
                          {r.is_hidden ? 'Approve' : 'Hide'}
                        </button>
                        <button
                          onClick={() => handleDeleteReview(r.id)}
                          className="text-xs font-bold py-1.5 px-3.5 rounded-lg border bg-white hover:bg-red-50 text-red-600 border-red-200 transition"
                        >
                          Delete
                        </button>
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>
          )}

          {/* TAB 6: SHIPPING METHODS MANAGER PANEL */}
          {activeTab === 'shipping' && (
            <div className="space-y-6">
              <div className="flex justify-between items-center">
                <div>
                  <h2 className="text-xl font-extrabold text-gray-900">Shipping Methods & Rates</h2>
                  <p className="text-xs text-gray-500 mt-1">Configure available carriers, estimated delivery ranges, and prices.</p>
                </div>
                <button
                  onClick={handleOpenAddShippingMethod}
                  className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2.5 px-4 rounded-lg transition shadow-2xs"
                >
                  + Add Shipping Method
                </button>
              </div>

              <div className="overflow-x-auto border border-gray-150 rounded-lg">
                <table className="min-w-full divide-y divide-gray-200 text-left text-xs text-gray-700">
                  <thead className="bg-gray-50 font-bold text-gray-900 uppercase tracking-wider">
                    <tr>
                      <th className="px-6 py-3.5">Carrier / Method</th>
                      <th className="px-6 py-3.5 text-right">Price</th>
                      <th className="px-6 py-3.5 text-center">Estimated Days</th>
                      <th className="px-6 py-3.5 text-center">Status</th>
                      <th className="px-6 py-3.5 text-center">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-200 bg-white">
                    {shippingMethods.length === 0 ? (
                      <tr>
                        <td colSpan={5} className="px-6 py-10 text-center text-gray-400 font-bold">
                          No shipping methods found.
                        </td>
                      </tr>
                    ) : (
                      shippingMethods.map((sm) => (
                        <tr key={sm.id} className="hover:bg-gray-50/50">
                          <td className="px-6 py-4 font-semibold text-gray-900 text-sm">
                            {sm.name}
                          </td>
                          <td className="px-6 py-4 text-right font-extrabold text-gray-900">
                            {new Intl.NumberFormat('fi-FI', { style: 'currency', currency: 'EUR' }).format(parseFloat(sm.price))}
                          </td>
                          <td className="px-6 py-4 text-center font-medium text-gray-600">
                            {sm.estimated_days} {sm.estimated_days === 1 ? 'day' : 'days'}
                          </td>
                          <td className="px-6 py-4 text-center">
                            <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                              sm.active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'
                            }`}>
                              {sm.active ? 'Active' : 'Inactive'}
                            </span>
                          </td>
                          <td className="px-6 py-4 text-center space-x-2">
                            <button
                              onClick={() => handleOpenEditShippingMethod(sm)}
                              className="text-blue-600 hover:text-blue-800 font-bold focus:underline"
                            >
                              Edit
                            </button>
                            <button
                              onClick={() => sm.id && handleDeleteShippingMethod(sm.id, sm.name)}
                              className="text-red-600 hover:text-red-800 font-bold focus:underline"
                            >
                              Delete
                            </button>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          )}

        </main>
      </div>

      {/* ADD / EDIT PRODUCT POPUP OVERLAY */}
      {showProductModal && (
        <div className="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true">
          <div className="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
            {/* Backdrop */}
            <div className="fixed inset-0 bg-black/60 transition-opacity" onClick={() => setShowProductModal(false)} />

            {/* Centering element */}
            <span className="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

            <div className="inline-block align-middle bg-white rounded-2xl text-left overflow-hidden shadow-2xl transform transition-all sm:my-8 sm:align-middle sm:max-w-xl sm:w-full">
              <form onSubmit={handleSaveProduct} className="p-6 sm:p-8 space-y-6">
                <div>
                  <h3 className="text-lg font-bold text-gray-900">
                    {editingProduct ? `Edit Catalog Details: ${editingProduct.name}` : 'Create New Product'}
                  </h3>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs text-gray-700 font-semibold">
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Product Name *</label>
                    <input
                      type="text"
                      required
                      value={productForm.name}
                      onChange={(e) => setProductForm({ ...productForm, name: e.target.value })}
                      placeholder="Smartphone X Pro"
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Brand *</label>
                    <input
                      type="text"
                      required
                      value={productForm.brand}
                      onChange={(e) => setProductForm({ ...productForm, brand: e.target.value })}
                      placeholder="BrandX"
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Price (€) *</label>
                    <input
                      type="text"
                      required
                      value={productForm.price}
                      onChange={(e) => setProductForm({ ...productForm, price: e.target.value })}
                      placeholder="599.99"
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Stock Quantity *</label>
                    <input
                      type="number"
                      required
                      value={productForm.stock_qty}
                      onChange={(e) => setProductForm({ ...productForm, stock_qty: Number(e.target.value) })}
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  <div className="sm:col-span-2">
                    <label className="block text-xs text-gray-600 mb-1">Category *</label>
                    <select
                      value={productForm.category_id}
                      onChange={(e) => setProductForm({ ...productForm, category_id: e.target.value })}
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500 bg-white"
                    >
                      {categories.map((c) => (
                        <option key={c.id} value={c.id}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                  <div className="sm:col-span-2">
                    <label className="block text-xs text-gray-600 mb-1">Description *</label>
                    <textarea
                      required
                      rows={3}
                      value={productForm.description}
                      onChange={(e) => setProductForm({ ...productForm, description: e.target.value })}
                      placeholder="Describe specifications and features..."
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>

                  {/* Dimensions Metric inputs */}
                  <div className="border-t border-gray-150 pt-4 sm:col-span-2">
                    <h4 className="text-xs font-bold text-gray-900 mb-3">Metric Logistics Specifications</h4>
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[10px] text-gray-600">
                      <div>
                        <label className="block mb-1">Weight (kg)</label>
                        <input
                          type="number"
                          step="0.01"
                          value={productForm.weight_metric}
                          onChange={(e) => setProductForm({ ...productForm, weight_metric: Number(e.target.value) })}
                          className="w-full rounded border-gray-300 py-1 px-2 focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                      <div>
                        <label className="block mb-1">Width (cm)</label>
                        <input
                          type="number"
                          step="0.1"
                          value={productForm.width_metric}
                          onChange={(e) => setProductForm({ ...productForm, width_metric: Number(e.target.value) })}
                          className="w-full rounded border-gray-300 py-1 px-2 focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                      <div>
                        <label className="block mb-1">Height (cm)</label>
                        <input
                          type="number"
                          step="0.1"
                          value={productForm.height_metric}
                          onChange={(e) => setProductForm({ ...productForm, height_metric: Number(e.target.value) })}
                          className="w-full rounded border-gray-300 py-1 px-2 focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                      <div>
                        <label className="block mb-1">Depth (cm)</label>
                        <input
                          type="number"
                          step="0.1"
                          value={productForm.depth_metric}
                          onChange={(e) => setProductForm({ ...productForm, depth_metric: Number(e.target.value) })}
                          className="w-full rounded border-gray-300 py-1 px-2 focus:ring-blue-500 focus:border-blue-500"
                        />
                      </div>
                    </div>
                  </div>
                </div>

                <div className="flex justify-end gap-3 border-t border-gray-150 pt-4">
                  <button
                    type="button"
                    onClick={() => setShowProductModal(false)}
                    className="bg-white border border-gray-300 hover:bg-gray-50 text-gray-700 font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Save Changes
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      )}

      {/* EDIT USER POPUP OVERLAY */}
      {showUserModal && (
        <div className="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true">
          <div className="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
            {/* Backdrop */}
            <div className="fixed inset-0 bg-black/60 transition-opacity" onClick={() => setShowUserModal(false)} />

            {/* Centering element */}
            <span className="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

            <div className="inline-block align-middle bg-white rounded-2xl text-left overflow-hidden shadow-2xl transform transition-all sm:my-8 sm:align-middle sm:max-w-md sm:w-full">
              <form onSubmit={handleUserFormSubmit} className="p-6 sm:p-8 space-y-6">
                <div>
                  <h3 className="text-lg font-bold text-gray-900">
                    Edit User Profile Settings
                  </h3>
                  <p className="text-xs text-gray-500 mt-1">Modify account authorization levels and active lock states.</p>
                </div>

                <div className="space-y-4">
                  <div>
                    <label className="block text-xs font-extrabold uppercase tracking-wider text-gray-400 mb-1.5">
                      Email Address *
                    </label>
                    <input
                      type="email"
                      required
                      value={userForm.email}
                      onChange={(e) => setUserForm({ ...userForm, email: e.target.value })}
                      className="block w-full rounded-lg border border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 bg-white"
                    />
                  </div>

                  <div>
                    <label className="block text-xs font-extrabold uppercase tracking-wider text-gray-400 mb-1.5">
                      Authorization Access Role *
                    </label>
                    <select
                      value={userForm.role}
                      onChange={(e) => setUserForm({ ...userForm, role: e.target.value })}
                      className="block w-full rounded-lg border border-gray-300 py-2 px-3 text-sm focus:border-blue-500 focus:ring-blue-500 bg-white"
                    >
                      <option value="user">USER</option>
                      <option value="admin">ADMIN</option>
                      <option value="support">SUPPORT</option>
                      <option value="sales">SALES</option>
                    </select>
                  </div>

                  <div className="flex items-center space-x-3 pt-2">
                    <input
                      type="checkbox"
                      id="is_locked"
                      checked={userForm.is_locked}
                      onChange={(e) => setUserForm({ ...userForm, is_locked: e.target.checked })}
                      className="h-4.5 w-4.5 rounded-sm border-gray-300 text-red-600 focus:ring-red-500 cursor-pointer"
                    />
                    <label htmlFor="is_locked" className="text-sm font-semibold text-gray-900 cursor-pointer">
                      Administrative Lock Account 🚫
                    </label>
                  </div>
                </div>

                <div className="flex justify-end gap-3 border-t border-gray-150 pt-4">
                  <button
                    type="button"
                    onClick={() => setShowUserModal(false)}
                    className="bg-white border border-gray-300 hover:bg-gray-50 text-gray-700 font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Save Changes
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      )}

      {/* ADD / EDIT SHIPPING METHOD POPUP OVERLAY */}
      {showShippingModal && (
        <div className="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true">
          <div className="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
            {/* Backdrop */}
            <div className="fixed inset-0 bg-black/60 transition-opacity" onClick={() => setShowShippingModal(false)} />

            {/* Centering element */}
            <span className="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

            <div className="inline-block align-middle bg-white rounded-2xl text-left overflow-hidden shadow-2xl transform transition-all sm:my-8 sm:align-middle sm:max-w-md sm:w-full">
              <form onSubmit={handleSaveShippingMethod} className="p-6 sm:p-8 space-y-6">
                <div>
                  <h3 className="text-lg font-bold text-gray-900">
                    {editingShippingMethod ? `Edit Shipping Method: ${editingShippingMethod.name}` : 'Create New Shipping Method'}
                  </h3>
                </div>

                <div className="space-y-4 text-xs text-gray-700 font-semibold font-sans">
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Carrier / Method Name *</label>
                    <input
                      type="text"
                      required
                      value={shippingForm.name}
                      onChange={(e) => setShippingForm({ ...shippingForm, name: e.target.value })}
                      placeholder="DHL Express"
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500 text-gray-900 border border-gray-300 font-medium"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Price (€) *</label>
                    <input
                      type="text"
                      required
                      value={shippingForm.price}
                      onChange={(e) => setShippingForm({ ...shippingForm, price: e.target.value })}
                      placeholder="9.90"
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500 text-gray-900 border border-gray-300 font-medium"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-600 mb-1">Estimated Days *</label>
                    <input
                      type="number"
                      required
                      min={1}
                      value={shippingForm.estimated_days}
                      onChange={(e) => setShippingForm({ ...shippingForm, estimated_days: Number(e.target.value) })}
                      className="w-full rounded-md border-gray-300 py-1.5 px-3 focus:ring-blue-500 focus:border-blue-500 text-gray-900 border border-gray-300 font-medium"
                    />
                  </div>

                  <div className="flex items-center space-x-3 pt-2">
                    <input
                      type="checkbox"
                      id="shipping_active"
                      checked={shippingForm.active}
                      onChange={(e) => setShippingForm({ ...shippingForm, active: e.target.checked })}
                      className="h-4.5 w-4.5 rounded-sm border-gray-300 text-blue-600 focus:ring-blue-500 cursor-pointer"
                    />
                    <label htmlFor="shipping_active" className="text-sm font-semibold text-gray-900 cursor-pointer">
                      Active (Visible to users at checkout)
                    </label>
                  </div>
                </div>

                <div className="flex justify-end gap-3 border-t border-gray-150 pt-4">
                  <button
                    type="button"
                    onClick={() => setShowShippingModal(false)}
                    className="bg-white border border-gray-300 hover:bg-gray-50 text-gray-700 font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    className="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs py-2 px-5 rounded-lg transition"
                  >
                    Save Changes
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
