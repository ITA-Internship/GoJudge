export interface Auth0Config {
  domain: string
  clientId: string
  audience: string
}

export type AppEnvConfig =
  | { configured: true; auth0: Auth0Config }
  | { configured: false; invalidVars: string[] }

const DOMAIN_RE = /^[a-z0-9-]+(\.[a-z0-9-]+)+$/i

function normalizeDomain(raw: string | undefined): string {
  const host = (raw?.trim() ?? '').replace(/^https:\/\//i, '').replace(/\/$/, '')
  return DOMAIN_RE.test(host) ? host : ''
}

export function loadAppEnvConfig(env: Partial<ImportMetaEnv> = import.meta.env): AppEnvConfig {
  const domain = normalizeDomain(env.VITE_AUTH0_DOMAIN)
  const clientId = env.VITE_AUTH0_CLIENT_ID?.trim() ?? ''
  const audience = env.VITE_AUTH0_AUDIENCE?.trim() ?? ''

  const invalidVars: string[] = []
  if (domain === '') invalidVars.push('VITE_AUTH0_DOMAIN')
  if (clientId === '') invalidVars.push('VITE_AUTH0_CLIENT_ID')
  if (audience === '') invalidVars.push('VITE_AUTH0_AUDIENCE')

  if (invalidVars.length > 0) {
    return { configured: false, invalidVars }
  }

  return {
    configured: true,
    auth0: { domain, clientId, audience },
  }
}
