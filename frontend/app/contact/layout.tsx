import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Contact Support | I Love Shopping",
  description: "Get in touch with customer service at I Love Shopping for assistance with purchases and shipping.",
};

export default function ContactLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
