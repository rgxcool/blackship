import { client as courseClient } from '@/client/course/client.gen';
import { createClient, createConfig } from '@/client/course/client';
import { client as universityClient } from '@/client/university/client.gen';

const configuredBaseUrl = import.meta.env.VITE_API_URL?.trim().replace(/\/+$/, '');

const clientConfig = {
  baseUrl: configuredBaseUrl || '/api/v1',
};

const countryClient = createClient(createConfig());

courseClient.setConfig(clientConfig);
universityClient.setConfig(clientConfig);
countryClient.setConfig(clientConfig);

export { courseClient, countryClient, universityClient };