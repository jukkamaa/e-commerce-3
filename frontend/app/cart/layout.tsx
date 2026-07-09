import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Shopping Cart | I Love Shopping",
  description: "Review your shopping basket, update quantities, and proceed to checkout.",
};

export default function CartLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
