import type { NextConfig } from "next";
import https from "https";
import tls from "tls";

if (process.env.NODE_TLS_REJECT_UNAUTHORIZED === "0") {
  https.globalAgent.options.rejectUnauthorized = false;
  tls.checkServerIdentity = () => undefined;
}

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
