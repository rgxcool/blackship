import { defineConfig } from '@hey-api/openapi-ts';

export default defineConfig({
  input: 'http://localhost:3000/api/v1/openapi.json',
  output: 'src/client/university',
  parser: {
    filters: {
      operations: {
        include: [
          'GET /filter-universities',
          'GET /get-university-by-id',
        ],
      },
    },
  },
  plugins: [
    {
      name: '@hey-api/client-fetch',
      baseUrl: false,
    },
    '@hey-api/typescript',
    '@hey-api/sdk',
    '@tanstack/react-query',
  ],
});