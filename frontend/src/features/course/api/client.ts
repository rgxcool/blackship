import { client } from '@/client/course/client.gen';

/**
 * The generated client is configured once, at runtime, so the same build works
 * with any backend URL supplied through the environment.
 */
const configuredBaseUrl = import.meta.env.VITE_API_URL?.trim().replace(/\/+$/, '');

client.setConfig({
  baseUrl: configuredBaseUrl || '/api/v1',
});

export { client as courseClient };
