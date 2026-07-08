import http from 'k6/http';
import { check, sleep } from 'k6';

// k6 Options - can be overridden via command-line flags or environment variables
export const options = {
  vus: parseInt(__ENV.VUS) || 10,
  duration: __ENV.DURATION || '1m',
  insecureSkipTLSVerify: true, // Bypass self-signed TLS cert on localhost:8080
};

const BASE_URL = __ENV.BASE_URL || 'https://localhost:8080/api/v1';
const STRIPE_SECRET_KEY = __ENV.STRIPE_SECRET_KEY || 'sk_test_51TmBfsFWKpq7lujWveGa5DBlUza6mgbSm1HYdMquFch5aOODGzlK71ekSYEzxDjr0UomCkXNeGsFMNPTj8DToum400PP4erS8d';

// Runtime probabilities and intervals
const SLEEP_INTERVAL = parseFloat(__ENV.SLEEP_INTERVAL) || 1.0;
const BUY_PROBABILITY = __ENV.BUY_PROBABILITY !== undefined ? parseFloat(__ENV.BUY_PROBABILITY) : 1.0;
const REVIEW_PROBABILITY = __ENV.REVIEW_PROBABILITY !== undefined ? parseFloat(__ENV.REVIEW_PROBABILITY) : 1.0;

// Helper to generate random string of exact length
function generateRandomString(length) {
  const chars = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';
  let result = '';
  const charsLength = chars.length;
  for (let i = 0; i < length; i++) {
    result += chars.charAt(Math.floor(Math.random() * charsLength));
  }
  return result;
}

export default function () {
  // 1. Browse Catalog: List Products
  const productsRes = http.get(`${BASE_URL}/products`);
  check(productsRes, {
    'products list returned 200': (r) => r.status === 200,
  });

  let productID = '';
  try {
    const data = JSON.parse(productsRes.body);
    const items = data.items || [];
    if (items.length > 0) {
      // Pick a random product from the list to distribute inventory load
      const randIdx = Math.floor(Math.random() * items.length);
      productID = items[randIdx].id;
    }
  } catch (e) {
    // Parse error fallback
  }

  // Fallback to standard product ID if list is empty or parse failed
  if (!productID) {
    productID = '91f9c0e1-bbb8-452e-aa4d-3fe87c1c4007';
  }

  sleep(SLEEP_INTERVAL);

  // 2. Fetch shipping methods
  const shippingRes = http.get(`${BASE_URL}/shipping-methods`);
  check(shippingRes, {
    'shipping methods returned 200': (r) => r.status === 200,
  });

  let shippingMethodID = 'e5f52c07-fbc7-48a5-be61-74a6752bcf3e'; // fallback standard shipping ID
  try {
    const methods = JSON.parse(shippingRes.body);
    if (methods && methods.length > 0) {
      shippingMethodID = methods[0].id;
    }
  } catch (e) {
    // Parse error fallback
  }

  sleep(SLEEP_INTERVAL);

  // 3. Register user (Creating a unique email/password per iteration)
  // All simulated emails prefix with "sim_user_" for easy cleanup identification
  const randSuffix = generateRandomString(8);
  const uniqueEmail = `sim_user_${__VU}_${__ITER}_${randSuffix}@example.com`;
  const registerPayload = JSON.stringify({
    email: uniqueEmail,
    password: 'TestPassword123!',
    captchaToken: '', // Bypassed if RECAPTCHA_SECRET is unset
  });

  const headers = { 'Content-Type': 'application/json' };
  const registerRes = http.post(`${BASE_URL}/auth/register`, registerPayload, { headers });
  
  const registered = check(registerRes, {
    'registration successful': (r) => r.status === 201 || r.status === 200,
  });

  if (!registered) {
    // If registration fails (e.g. rate limit, captcha blocker), abort this iteration
    sleep(SLEEP_INTERVAL);
    return;
  }

  // Extract JWT access token from registration response
  let token = '';
  try {
    const registerData = JSON.parse(registerRes.body);
    token = registerData.access_token;
  } catch (e) {
    // Parse error
  }

  if (!token) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  const authHeaders = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${token}`,
  };

  // Determine if this VU iteration should proceed with buying
  const shouldBuy = Math.random() <= BUY_PROBABILITY;
  if (!shouldBuy) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  // 4. Add product to user cart
  const cartPayload = JSON.stringify({
    product_id: productID,
    qty: 1,
  });
  const cartRes = http.post(`${BASE_URL}/cart/items`, cartPayload, { headers: authHeaders });
  check(cartRes, {
    'added product to cart': (r) => r.status === 200,
  });

  sleep(SLEEP_INTERVAL);

  // 5. Checkout (Create Order)
  const checkoutPayload = JSON.stringify({
    shipping_address: {
      full_name: 'Simulated Buyer',
      line1: '123 Simulation Ave',
      city: 'Helsinki',
      postal_code: '00100',
      country: 'FI',
    },
    billing_address: {
      full_name: 'Simulated Buyer',
      line1: '123 Simulation Ave',
      city: 'Helsinki',
      postal_code: '00100',
      country: 'FI',
    },
    shipping_method_id: shippingMethodID,
  });

  const orderRes = http.post(`${BASE_URL}/orders`, checkoutPayload, { headers: authHeaders });
  const orderCreated = check(orderRes, {
    'order created': (r) => r.status === 201,
  });

  if (!orderCreated) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  let orderID = '';
  let clientSecret = '';
  try {
    const orderData = JSON.parse(orderRes.body);
    orderID = orderData.order_id;
    clientSecret = orderData.client_secret;
  } catch (e) {
    // Parse error
  }

  if (!orderID || !clientSecret) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  // Extract Stripe PaymentIntent ID from clientSecret (format: pi_xxxx_secret_yyyy)
  const piParts = clientSecret.split('_secret_');
  const paymentIntentID = piParts[0];

  // 6. Confirm Stripe payment directly on Stripe API
  // Authenticaton via Bearer token works directly with Stripe's REST API
  const stripeHeaders = {
    'Authorization': `Bearer ${STRIPE_SECRET_KEY}`,
    'Content-Type': 'application/x-www-form-urlencoded',
  };
  const stripePayload = 'payment_method=pm_card_visa'; // Test card that always succeeds
  const stripeRes = http.post(
    `https://api.stripe.com/v1/payment_intents/${paymentIntentID}/confirm`,
    stripePayload,
    { headers: stripeHeaders }
  );

  const paymentConfirmedStripe = check(stripeRes, {
    'stripe payment intent confirmed': (r) => r.status === 200,
  });

  if (!paymentConfirmedStripe) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  // 7. Confirm payment status on backend
  const backendConfirmPayload = JSON.stringify({
    order_id: orderID,
    payment_intent_id: paymentIntentID,
  });
  const backendConfirmRes = http.post(`${BASE_URL}/payments/confirm`, backendConfirmPayload, { headers: authHeaders });
  
  const paid = check(backendConfirmRes, {
    'order status transitioned to PAID': (r) => r.status === 200,
  });

  if (!paid) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  sleep(SLEEP_INTERVAL);

  // Determine if this VU iteration should write a review
  const shouldReview = Math.random() <= REVIEW_PROBABILITY;
  if (!shouldReview) {
    sleep(SLEEP_INTERVAL);
    return;
  }

  // 8. Submit Randomized Product Review
  const rating = Math.floor(Math.random() * 5) + 1; // Random rating between 1 and 5
  const randomTitle = generateRandomString(32);     // Random 32-character title
  const randomBody = generateRandomString(32);      // Random 32-character comment body

  const reviewPayload = JSON.stringify({
    rating: rating,
    title: randomTitle,
    body: randomBody,
  });

  const reviewRes = http.post(`${BASE_URL}/products/${productID}/reviews`, reviewPayload, { headers: authHeaders });
  check(reviewRes, {
    'review submitted successfully': (r) => r.status === 201,
  });

  sleep(SLEEP_INTERVAL);
}
