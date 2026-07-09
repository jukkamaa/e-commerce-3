import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Account Hub | I Love Shopping",
  description: "Manage your profile, active order shipments, and security settings.",
};

export default function AccountLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
