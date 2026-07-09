import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Register | I Love Shopping",
  description: "Create a secure account on I Love Shopping to track orders and save shipping preferences.",
};

export default function RegisterLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
