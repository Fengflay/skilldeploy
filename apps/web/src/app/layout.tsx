import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SkillDeploy - Claude Code Skill Marketplace & Deployment",
  description:
    "Browse, bundle, and deploy Claude Code skills to your servers. SSH, Docker, and Agent deployment modes.",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
