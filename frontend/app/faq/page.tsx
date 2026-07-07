'use client';

import { useState } from 'react';

interface FAQItem {
  question: string;
  answer: string;
}

export default function FAQPage() {
  const [openIndex, setOpenIndex] = useState<number | null>(null);

  const faqs: FAQItem[] = [
    {
      question: 'What are your shipping rates and estimated delivery times?',
      answer: 'We offer multiple shipping speeds. Standard shipping typically takes 3-5 business days (€4.90, free for orders over €50). Express shipping takes 1-2 business days (€9.90). All rates and days are dynamically fetched from our shipping carrier API during checkout.',
    },
    {
      question: 'Which payment methods are accepted?',
      answer: 'We support secure card payments (Visa, Mastercard, American Express) processed through Stripe. Card transactions are fully encrypted and tokenized client-side for maximum security compliance.',
    },
    {
      question: 'What is your refund and return policy?',
      answer: 'We offer a 30-day return window. If you are not satisfied with your purchase, you can return it for a full refund. Self-service order cancellations are also supported directly from the Account Hub page if the order is still processing.',
    },
    {
      question: 'Is my data encrypted and secure?',
      answer: 'Yes, security is a priority. Sensitive PII (Personally Identifiable Information), credentials, and address information are encrypted at rest in our database. Web transit is encrypted using local TLS certificates, and routes are protected by rate-limiters.',
    },
  ];

  const toggleFAQ = (index: number) => {
    setOpenIndex(openIndex === index ? null : index);
  };

  return (
    <div className="max-w-4xl mx-auto px-6 py-16">
      <div className="text-center mb-12">
        <h1 className="text-3xl font-extrabold text-gray-900 tracking-tight sm:text-4xl">
          Frequently Asked Questions
        </h1>
        <p className="mt-2 text-sm text-gray-500">
          Find quick answers regarding our shipping methods, secure payment services, and refund options.
        </p>
      </div>

      <div className="space-y-4">
        {faqs.map((faq, idx) => {
          const isOpen = openIndex === idx;
          return (
            <div
              key={idx}
              className="bg-white border border-gray-200 rounded-xl overflow-hidden shadow-2xs transition-all"
            >
              <button
                type="button"
                onClick={() => toggleFAQ(idx)}
                aria-expanded={isOpen}
                aria-controls={`faq-answer-${idx}`}
                id={`faq-button-${idx}`}
                className="w-full flex items-center justify-between p-5 text-left font-bold text-gray-800 hover:text-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-500 transition-colors"
              >
                <span className="text-sm sm:text-base leading-relaxed">{faq.question}</span>
                <span className="text-xl ml-4 font-normal text-gray-400 select-none">
                  {isOpen ? '−' : '+'}
                </span>
              </button>
              
              <div
                id={`faq-answer-${idx}`}
                role="region"
                aria-labelledby={`faq-button-${idx}`}
                className={`transition-all duration-250 ease-in-out ${
                  isOpen ? 'max-h-[300px] border-t border-gray-100 p-5 bg-gray-50/50' : 'max-h-0 overflow-hidden'
                }`}
              >
                <p className="text-xs sm:text-sm text-gray-600 leading-relaxed font-medium">
                  {faq.answer}
                </p>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
