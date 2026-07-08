import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 50 }, // Ramp-up to 50 concurrent users
    { duration: '1m', target: 50 },  // Maintain load at 50 users
    { duration: '30s', target: 0 },  // Ramp-down
  ],
  thresholds: {
    // Assert 90% of requests complete within 2 seconds
    http_req_duration: ['p(90)<2000'],
    // Assert overall request error rate is less than 5% under load
    http_req_failed: ['rate<0.05'],
  },
  // Ignore self-signed certificates in development environments
  insecureSkipTLSVerify: true,
};

const BASE_URL = __ENV.BASE_URL || 'https://localhost:8080/api/v1';

export default function () {
  // 1. Browse Catalog: List Categories
  let res = http.get(`${BASE_URL}/categories`);
  check(res, {
    'categories list returned 200': (r) => r.status === 200,
  });
  sleep(1);

  // 2. Browse Catalog: List Products
  res = http.get(`${BASE_URL}/products`);
  check(res, {
    'products list returned 200': (r) => r.status === 200,
  });

  // Extract a product ID dynamically if possible, or fallback to a UUID
  let productID = 'aa410705-d674-4a1d-a0da-6f491780bd6e';
  try {
    const products = JSON.parse(res.body);
    if (products && products.length > 0) {
      productID = products[0].id;
    }
  } catch (e) {
    // Ignore JSON parse errors
  }
  sleep(1);

  // 3. Search Products
  res = http.get(`${BASE_URL}/products?q=mouse`);
  check(res, {
    'product search returned 200': (r) => r.status === 200,
  });
  sleep(1);

  // 4. Register customer account
  const uniqueEmail = `loadtest_${Math.random()}_${Date.now()}@example.com`;
  const registerPayload = JSON.stringify({
    email: uniqueEmail,
    password: 'Password123!',
    captchaToken: 'dummy-token-bypass', // Allowed in test mode by test key
  });

  const headers = { 'Content-Type': 'application/json' };
  res = http.post(`${BASE_URL}/auth/register`, registerPayload, { headers });
  check(res, {
    'register completed': (r) => r.status === 201 || r.status === 200,
  });
  sleep(1);

  // 5. Login customer account
  const loginPayload = JSON.stringify({
    email: uniqueEmail,
    password: 'Password123!',
  });

  res = http.post(`${BASE_URL}/auth/login`, loginPayload, { headers });
  const loginCheck = check(res, {
    'login returned 200': (r) => r.status === 200,
  });

  let token = null;
  if (loginCheck) {
    try {
      const resp = JSON.parse(res.body);
      token = resp.access_token;
    } catch (e) {
      // Ignore JSON parse errors
    }
  }
  sleep(1);

  // 6. Get Shipping Methods
  res = http.get(`${BASE_URL}/shipping-methods`);
  check(res, {
    'shipping methods list returned 200': (r) => r.status === 200,
  });

  let shippingMethodID = '';
  try {
    const methods = JSON.parse(res.body);
    if (methods && methods.length > 0) {
      shippingMethodID = methods[0].id;
    }
  } catch (e) {
    // Ignore JSON parse errors
  }
  sleep(1);

  // 7. Add Product to Shopping Cart (Guest or Logged in User)
  const cartHeaders = { 'Content-Type': 'application/json' };
  if (token) {
    cartHeaders['Authorization'] = `Bearer ${token}`;
  }

  const cartPayload = JSON.stringify({
    product_id: productID,
    qty: 1,
  });

  res = http.post(`${BASE_URL}/cart/items`, cartPayload, { headers: cartHeaders });
  check(res, {
    'added item to cart': (r) => r.status === 200,
  });

  // Extract cart token cookie for guest checkouts
  let cartTokenCookie = '';
  const cookies = res.cookies;
  if (cookies && cookies.cart_token && cookies.cart_token.length > 0) {
    cartTokenCookie = cookies.cart_token[0].value;
  }
  sleep(1);

  // 8. Checkout: Place order
  if (shippingMethodID) {
    const checkoutHeaders = { 'Content-Type': 'application/json' };
    if (token) {
      checkoutHeaders['Authorization'] = `Bearer ${token}`;
    }
    if (cartTokenCookie) {
      checkoutHeaders['Cookie'] = `cart_token=${cartTokenCookie}`;
    }

    const checkoutPayload = JSON.stringify({
      email: token ? undefined : uniqueEmail,
      shipping_address: {
        full_name: 'Load Test Customer',
        line1: '123 Performance Way',
        city: 'Loadville',
        postal_code: '90001',
        country: 'US',
      },
      billing_address: {
        full_name: 'Load Test Customer',
        line1: '123 Performance Way',
        city: 'Loadville',
        postal_code: '90001',
        country: 'US',
      },
      shipping_method_id: shippingMethodID,
    });

    res = http.post(`${BASE_URL}/orders`, checkoutPayload, { headers: checkoutHeaders });
    check(res, {
      'order placement completed': (r) => r.status === 201 || r.status === 200,
    });
  }
  sleep(2);
}
