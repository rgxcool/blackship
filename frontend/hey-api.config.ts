import { defineConfig } from '@hey-api/openapi-ts';

export default defineConfig({
  input: 'http://localhost:3000/api/v1/openapi.json',
  output: 'src/client/course',
  parser: {
    filters: {
      operations: {
        include: [
          'GET /filter-courses',
          'GET /get-course-filter-options',
          'GET /get-course-by-id/{id}',
          'Get /'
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
