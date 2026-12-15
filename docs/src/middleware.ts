import { defineMiddleware } from 'astro:middleware';

// Starlight owns the HTML element. Set the product at build time, before first paint.
export const onRequest = defineMiddleware(async (_, next) => {
  const response = await next();
  if (!response.headers.get('content-type')?.includes('text/html')) return response;
  let html = await response.text();
  // Pages serves the error document as a file, without a directory index.
  if (response.status === 404) {
    const base = import.meta.env.BASE_URL;
    html = html.replaceAll(base + '404/', base + '404.html');
  }
  return new Response(html.replace('<html ', '<html data-product="agentctl" '), response);
});
