import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  // Catches links to pages that don't exist at compile time
  typedRoutes: true,
}

export default nextConfig
