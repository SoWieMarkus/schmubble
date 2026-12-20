import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'

import i18n from '@/i18n'

import { Login, Register } from './Auth'

function renderPage(
  path: string,
  passwordRegistrationEnabled: boolean,
  passwordLoginEnabled = true,
) {
  vi.stubGlobal('fetch', (url: string) =>
    Promise.resolve(
      url.endsWith('/auth/config')
        ? Response.json({ passwordRegistrationEnabled, passwordLoginEnabled, ssoName: 'Pocket ID' })
        : Response.json(
            { code: 'unauthenticated' },
            { status: 401, headers: { 'Content-Type': 'application/problem+json' } },
          ),
    ),
  )
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter initialEntries={[path]}>
        {path.startsWith('/login') ? <Login /> : <Register />}
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeAll(() => i18n.changeLanguage('en'))

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Login', () => {
  it('offers the login provider and explains why it failed', async () => {
    renderPage('/login?ssoError=sso_username_taken', true)
    expect(await screen.findByRole('button', { name: 'Log in with Pocket ID' })).toBeEnabled()
    expect(screen.getByRole('alert')).toHaveTextContent('An account with this name already exists.')
  })

  it('only offers the login provider when passwords are turned off', async () => {
    renderPage('/login', false, false)
    expect(await screen.findByRole('button', { name: 'Log in with Pocket ID' })).toBeEnabled()
    expect(screen.queryByLabelText('Username')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Password')).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Register' })).not.toBeInTheDocument()
  })
})

it('shows the form without asking again and again when the server is down', async () => {
  let asked = 0
  vi.stubGlobal('fetch', (url: string) => {
    if (url.endsWith('/auth/config')) asked++
    return Promise.resolve(new Response(null, { status: url.endsWith('/account') ? 401 : 502 }))
  })
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter initialEntries={['/login']}>
        <Login />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  expect(await screen.findByLabelText('Password')).toBeVisible()
  await new Promise((resolve) => setTimeout(resolve, 100))
  expect(asked).toBe(1)
})

describe('Register', () => {
  it.each([true, false])('shows the password form only if allowed: %s', async (allowed) => {
    renderPage('/register', allowed)
    expect(await screen.findByRole('button', { name: 'Log in with Pocket ID' })).toBeEnabled()
    expect(screen.queryAllByLabelText('Password')).toHaveLength(allowed ? 1 : 0)
    expect(screen.queryAllByText(/created automatically/)).toHaveLength(allowed ? 0 : 1)
  })
})
