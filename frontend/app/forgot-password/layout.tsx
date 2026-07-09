import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Forgot Password | I Love Shopping",
  description: "Recover your secure I Love Shopping account credentials using your email address.",
};

export default function ForgotPasswordLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
