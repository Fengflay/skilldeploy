import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  transpilePackages: ["@skilldeploy/db", "@skilldeploy/shared"],
};

export default nextConfig;
