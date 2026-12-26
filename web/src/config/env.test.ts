import { describe, expect, it } from 'vitest'
import { loadAppEnvConfig } from './env'

describe('loadAppEnvConfig', () => {
  it('returns configured Auth0 settings when required env vars are valid', () => {
    expect(
      loadAppEnvConfig({
        VITE_AUTH0_DOMAIN: '  example.us.auth0.com  ',
        VITE_AUTH0_CLIENT_ID: '  client-123  ',
        VITE_AUTH0_AUDIENCE: '  https://gojudge-api  ',
      }),
    ).toEqual({
      configured: true,
      auth0: {
        domain: 'example.us.auth0.com',
        clientId: 'client-123',
        audience: 'https://gojudge-api',
      },
    })
  })

  it('normalizes an https URL domain with trailing slash to its bare host', () => {
    expect(
      loadAppEnvConfig({
        VITE_AUTH0_DOMAIN: 'https://example.us.auth0.com/',
        VITE_AUTH0_CLIENT_ID: 'client-123',
        VITE_AUTH0_AUDIENCE: 'https://gojudge-api',
      }),
    ).toEqual({
      configured: true,
      auth0: {
        domain: 'example.us.auth0.com',
        clientId: 'client-123',
        audience: 'https://gojudge-api',
      },
    })
  })

  it('lists missing variable names when Auth0 configuration is incomplete', () => {
    expect(loadAppEnvConfig({})).toEqual({
      configured: false,
      invalidVars: ['VITE_AUTH0_DOMAIN', 'VITE_AUTH0_CLIENT_ID', 'VITE_AUTH0_AUDIENCE'],
    })
  })

  it.each([
    'http://insecure.auth0.com',
    'https://example.auth0.com/some/path',
    'example.auth0.com/path',
    'bad domain',
    'localhost',
    'https://',
  ])('rejects invalid Auth0 domain %s', (domain) => {
    expect(
      loadAppEnvConfig({
        VITE_AUTH0_DOMAIN: domain,
        VITE_AUTH0_CLIENT_ID: 'client-123',
        VITE_AUTH0_AUDIENCE: 'https://gojudge-api',
      }),
    ).toEqual({
      configured: false,
      invalidVars: ['VITE_AUTH0_DOMAIN'],
    })
  })
})
