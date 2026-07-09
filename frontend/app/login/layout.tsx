import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Sign In | I Love Shopping",
  description: "Sign in to your secure account to manage your profile, view orders, and checkout.",
};

export default function LoginLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
