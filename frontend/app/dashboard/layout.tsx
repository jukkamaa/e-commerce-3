import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Admin Panel | I Love Shopping",
  description: "Admin control panel for managing products catalog, role hierarchy, orders, and reviews.",
};

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
