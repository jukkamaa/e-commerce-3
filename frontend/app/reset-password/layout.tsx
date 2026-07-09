import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Reset Password | I Love Shopping",
  description: "Set a new secure password for your I Love Shopping account.",
};

export default function ResetPasswordLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
