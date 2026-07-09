import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Verify Email | I Love Shopping",
  description: "Confirm your email address to activate your new I Love Shopping account.",
};

export default function VerifyEmailLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
