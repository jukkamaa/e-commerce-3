import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "FAQ | I Love Shopping",
  description: "Find answers to frequently asked questions about shipping, payments, returns, and security.",
};

export default function FAQLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
