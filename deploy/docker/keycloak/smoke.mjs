import crypto from 'node:crypto'

const issuer = (process.env.KEYCLOAK_SMOKE_ISSUER || 'http://localhost:18080/realms/cognitive').replace(/\/$/, '')
const clientId = process.env.KEYCLOAK_SMOKE_CLIENT_ID || 'cognitive-web'
const username = process.env.KEYCLOAK_SMOKE_USERNAME || 'cognitive-dev'
const password = process.env.KEYCLOAK_SMOKE_PASSWORD || 'cognitive-dev'
const redirectUri = process.env.KEYCLOAK_SMOKE_REDIRECT_URI || 'http://localhost:5175/'

const base64url = value => value.toString('base64url')
const verifier = base64url(crypto.randomBytes(48))
const challenge = base64url(crypto.createHash('sha256').update(verifier).digest())
const authorizationUrl = new URL(`${issuer}/protocol/openid-connect/auth`)

for (const [key, value] of Object.entries({
  client_id: clientId,
  redirect_uri: redirectUri,
  response_type: 'code',
  response_mode: 'query',
  scope: 'openid profile email',
  state: base64url(crypto.randomBytes(18)),
  nonce: base64url(crypto.randomBytes(18)),
  code_challenge: challenge,
  code_challenge_method: 'S256'
})) {
  authorizationUrl.searchParams.set(key, value)
}

const loginPage = await fetch(authorizationUrl, { redirect: 'manual' })
const html = await loginPage.text()
const form = html.match(/<form[^>]*action="([^"]+)"[^>]*>/i)
if (!form) {
  throw new Error(`Keycloak login form not found (status ${loginPage.status})`)
}

const loginAction = form[1].replaceAll('&amp;', '&')
const cookies = typeof loginPage.headers.getSetCookie === 'function'
  ? loginPage.headers.getSetCookie().map(value => value.split(';', 1)[0]).join('; ')
  : (loginPage.headers.get('set-cookie') || '')
    .split(/,(?=[^;,]+=)/)
    .map(value => value.split(';', 1)[0])
    .join('; ')

const loginResponse = await fetch(loginAction, {
  method: 'POST',
  redirect: 'manual',
  headers: {
    'Content-Type': 'application/x-www-form-urlencoded',
    Cookie: cookies
  },
  body: new URLSearchParams({ username, password, credentialId: '' })
})
const location = loginResponse.headers.get('location')
if (!location) {
  throw new Error(`Keycloak login did not redirect (status ${loginResponse.status})`)
}
const code = new URL(location).searchParams.get('code')
if (!code) {
  throw new Error(`Authorization response has no code: ${location}`)
}

const tokenResponse = await fetch(`${issuer}/protocol/openid-connect/token`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
  body: new URLSearchParams({
    grant_type: 'authorization_code',
    client_id: clientId,
    redirect_uri: redirectUri,
    code,
    code_verifier: verifier
  })
})
const token = await tokenResponse.json()
if (!tokenResponse.ok || !token.access_token) {
  throw new Error(`Token exchange failed (status ${tokenResponse.status}): ${JSON.stringify(token)}`)
}

const payload = JSON.parse(Buffer.from(token.access_token.split('.')[1], 'base64url').toString('utf8'))
const result = {
  issuer: payload.iss,
  audience: payload.aud,
  subject_present: Boolean(payload.sub),
  username: payload.preferred_username,
  tenant_id: payload.tenant_id,
  org_id: payload.org_id,
  groups: payload.groups,
  roles: payload.realm_access?.roles,
  scope: payload.scope,
  pkce_flow: 'authorization_code + S256'
}

if (process.env.COGNITIVE_API_URL) {
  const meResponse = await fetch(`${process.env.COGNITIVE_API_URL.replace(/\/$/, '')}/api/auth/me`, {
    headers: { Authorization: `Bearer ${token.access_token}` }
  })
  const body = await meResponse.text()
  if (!meResponse.ok) {
    throw new Error(`Cognitive /api/auth/me failed (status ${meResponse.status}): ${body}`)
  }
  result.cognitive_me = JSON.parse(body)
}

process.stdout.write(`${JSON.stringify(result, null, 2)}\n`)
