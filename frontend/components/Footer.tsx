import Link from 'next/link';

export default function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <footer className="bg-white border-t border-gray-200 mt-auto">
      <div className="max-w-7xl mx-auto py-10 px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
          {/* Logo & Slogan */}
          <div className="space-y-4">
            <Link href="/" className="text-xl font-bold text-blue-600 focus:outline-none focus:underline">
              E-SHOP
            </Link>
            <p className="text-xs text-gray-500 max-w-xs leading-relaxed">
              A premium, high-performance, secure, and fully accessible B2C shopping experience.
            </p>
          </div>

          {/* Quick links */}
          <div>
            <h3 className="text-xs font-bold text-gray-400 uppercase tracking-wider">Company</h3>
            <ul className="mt-4 space-y-2">
              <li>
                <Link href="/about" className="text-xs text-gray-500 hover:text-blue-600 transition font-medium focus:outline-none focus:underline">
                  About Us
                </Link>
              </li>
              <li>
                <Link href="/contact" className="text-xs text-gray-500 hover:text-blue-600 transition font-medium focus:outline-none focus:underline">
                  Contact Support
                </Link>
              </li>
              <li>
                <Link href="/faq" className="text-xs text-gray-500 hover:text-blue-600 transition font-medium focus:outline-none focus:underline">
                  FAQ
                </Link>
              </li>
            </ul>
          </div>

          {/* Legal / Policies */}
          <div>
            <h3 className="text-xs font-bold text-gray-400 uppercase tracking-wider">Legal</h3>
            <ul className="mt-4 space-y-2">
              <li>
                <Link href="/terms" className="text-xs text-gray-500 hover:text-blue-600 transition font-medium focus:outline-none focus:underline">
                  Terms & Conditions
                </Link>
              </li>
              <li>
                <Link href="/terms#privacy-policy" className="text-xs text-gray-500 hover:text-blue-600 transition font-medium focus:outline-none focus:underline">
                  Privacy Policy
                </Link>
              </li>
            </ul>
          </div>
        </div>

        {/* Bottom Section */}
        <div className="mt-8 border-t border-gray-150 pt-8 flex flex-col sm:flex-row justify-between items-center gap-4">
          <p className="text-2xs font-semibold text-gray-400">
            &copy; {currentYear} I Love Shopping. All rights reserved.
          </p>
          <div className="flex space-x-6 text-xs text-gray-400">
            <span>Stripe Payments Sim.</span>
            <span>2FA Authenticated Admins</span>
            <span>TLS Secured</span>
          </div>
        </div>
      </div>
    </footer>
  );
}
