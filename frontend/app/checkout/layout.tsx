import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Secure Checkout | I Love Shopping",
  description: "Complete your purchase securely. Enter shipping options and process payments via Stripe.",
};

export default function CheckoutLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
