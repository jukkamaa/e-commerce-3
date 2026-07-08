import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  async rewrites() {
    const apiURL = process.env.INTERNAL_API_URL || "https://api:8080";
    return [
      {
        source: "/api/v1/:path*",
        destination: `${apiURL}/api/v1/:path*`, // Docker network internal URL for API
      },
    ];
  },
};

export default nextConfig;
