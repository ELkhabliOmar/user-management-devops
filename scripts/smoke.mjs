// Test d'intégration via la gateway : node scripts/smoke.mjs
// Nécessite Node.js 20+ et docker compose up -d --build.
import assert from 'node:assert/strict';

const base = process.env.BASE_URL || 'http://127.0.0.1:8080';

async function request(method, path, expectedStatus, body) {
  const response = await fetch(base + path, {
    method,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(10000)
  });
  const text = await response.text();
  assert.equal(response.status, expectedStatus,
    method + ' ' + path + ': expected ' + expectedStatus + ', got ' + response.status + ' ' + text);
  console.log('OK', method, path, response.status);
  return text ? JSON.parse(text) : undefined;
}

let id;
try {
  const health = await request('GET', '/api/health', 200);
  assert.equal(health.status, 'ok');
  assert.ok(Array.isArray(await request('GET', '/api/users', 200)));
  const email = 'smoke-' + Date.now() + '@example.com';
  const input = { name: 'Smoke test', email, role: 'user' };
  const created = await request('POST', '/api/users', 201, input);
  id = created.id;
  assert.ok(Number.isInteger(id) && id > 0);
  assert.equal(created.email, email);
  const saved = await request('GET', '/api/users/' + id, 200);
  assert.equal(saved.name, input.name);
  await request('POST', '/api/users', 409, input);
  await request('POST', '/api/users', 400, { ...input, email: 'invalid' });
  const updated = await request('PUT', '/api/users/' + id, 200, {
    ...input, name: 'Updated by smoke test', role: 'admin'
  });
  assert.equal(updated.name, 'Updated by smoke test');
  assert.equal(updated.role, 'admin');
  await request('DELETE', '/api/users/' + id, 204);
  await request('GET', '/api/users/' + id, 404);
  id = undefined;
  const page = await fetch(base + '/', { signal: AbortSignal.timeout(10000) });
  assert.equal(page.status, 200);
  assert.match(await page.text(), /<app-root>/);
  console.log('OK frontend served through gateway');
  console.log('All smoke tests passed.');
} catch (error) {
  console.error(error);
  process.exitCode = 1;
} finally {
  if (id !== undefined) {
    try { await fetch(base + '/api/users/' + id, { method: 'DELETE', signal: AbortSignal.timeout(10000) }); }
    catch { /* Best-effort cleanup if the stack is unavailable. */ }
  }
}
