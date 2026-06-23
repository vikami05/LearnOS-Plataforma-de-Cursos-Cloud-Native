import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  output: 'standalone',
  allowedDevOrigins: ['localhost', '127.0.0.1', '192.168.1.34', '172.23.240.1'],
  async rewrites() {
    const apiGatewayUrl = process.env.API_GATEWAY_INTERNAL_URL || 'http://localhost:8080';

    return [
      {
        source: '/api/:path*',
        destination: `${apiGatewayUrl}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
