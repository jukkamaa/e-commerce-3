import Link from 'next/link';

export const metadata = {
  title: 'Terms & Conditions | I Love Shopping',
  description: 'Read our Terms of Service and Privacy Policy. Understand how we collect, use, and protect your personal data.',
};

export default function TermsPage() {
  return (
    <div className="max-w-4xl mx-auto px-6 py-16 text-gray-800">
      <div className="text-center mb-12">
        <h1 className="text-3xl font-extrabold text-gray-900 tracking-tight sm:text-4xl">
          Terms & Conditions
        </h1>
        <p className="mt-2 text-sm text-gray-500">
          Last updated: July 13, 2026. Please read our Terms of Service and Privacy Policy carefully.
        </p>
      </div>

      <div className="bg-white rounded-xl border border-gray-200 shadow-2xs p-6 sm:p-10 space-y-10">
        
        {/* Section: Terms of Service */}
        <section className="space-y-4" aria-labelledby="terms-of-service">
          <h2 id="terms-of-service" className="text-xl font-bold text-gray-900 border-b border-gray-100 pb-2">
            1. Terms of Service
          </h2>
          <p className="text-sm leading-relaxed text-gray-600 font-medium">
            Welcome to I Love Shopping. By accessing or using our website, you agree to be bound by these terms. 
            If you do not agree, please do not use our services.
          </p>
          <div className="space-y-3 pl-4 border-l-2 border-blue-500">
            <h3 className="text-sm font-bold text-gray-800">User Accounts & Security</h3>
            <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
              When creating an account, you must provide accurate info. Administrators are strictly required to enable 
              and verify two-factor authentication (2FA) to maintain account access. You are responsible for keeping 
              your session tokens and credentials secure.
            </p>
            
            <h3 className="text-sm font-bold text-gray-800">Purchases & Shipping</h3>
            <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
              We process payments securely via Stripe Card tokenization. Stock inventory is decremented atomically 
              upon successful checkout. Shipping rates and delivery estimates depend on your location and selection.
            </p>
          </div>
        </section>

        {/* Section: Privacy Policy */}
        <section className="space-y-4" aria-labelledby="privacy-policy">
          <h2 id="privacy-policy" className="text-xl font-bold text-gray-900 border-b border-gray-100 pb-2">
            2. Privacy Policy
          </h2>
          <p className="text-sm leading-relaxed text-gray-600 font-medium">
            We value your privacy and commit to safeguarding your personal data in accordance with best practices.
          </p>
          
          <div className="space-y-4">
            <div>
              <h3 className="text-sm font-bold text-gray-800">What Data We Collect</h3>
              <ul className="list-disc pl-5 mt-2 space-y-1 text-xs sm:text-sm text-gray-500">
                <li>Account credentials (emails, passwords stored securely using bcrypt hashing).</li>
                <li>Personally Identifiable Information (PII) including full names, phone numbers, and addresses.</li>
                <li>Order details and transaction history.</li>
                <li>Session activity tokens stored in HTTP-only cookies or memory-only variables.</li>
              </ul>
            </div>

            <div>
              <h3 className="text-sm font-bold text-gray-800">Data Encryption & Rest Protection</h3>
              <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
                All sensitive customer data (such as emails, PII, shipping addresses, order details, and session tokens) 
                is encrypted at rest using industry-standard symmetric cryptosystems. In transit, data is protected 
                via TLS encryption.
              </p>
            </div>

            <div>
              <h3 className="text-sm font-bold text-gray-800">Cookies & Tracking</h3>
              <p className="text-xs sm:text-sm text-gray-500 leading-relaxed">
                We use secure, HTTP-only SameSite cookies to manage refresh tokens. Anonymous visitor carts are 
                temporarily cached in client-side cookies and automatically merged into the database upon registration or login.
              </p>
            </div>
          </div>
        </section>

        {/* Support details */}
        <div className="pt-6 border-t border-gray-150 text-center">
          <p className="text-xs text-gray-400">
            For questions regarding these terms, please contact our support team at the{' '}
            <Link href="/contact" className="text-blue-600 hover:underline font-bold">
              Contact Page
            </Link>.
          </p>
        </div>
      </div>
    </div>
  );
}
