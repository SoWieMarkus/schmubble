import '@fontsource-variable/fraunces'
import '@fontsource-variable/bricolage-grotesque'
import '@fontsource-variable/inter'
import './index.css'
import './i18n'

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Tooltip } from 'radix-ui'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { Toaster } from 'sonner'

import { ApiError } from './api/client'
import App from './App'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: true,
      // Client errors will not fix themselves, only retry network trouble.
      retry: (count, err) => !(err instanceof ApiError && err.status < 500) && count < 2,
    },
  },
})

const root = document.getElementById('root')
if (!root) throw new Error('missing #root')

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <Tooltip.Provider>
        <App />
        <Toaster
          position="top-center"
          // Toasts at the bottom of a puzzle sit just above its rack, see PuzzlePlay.
          offset={{ top: 24, left: 24, right: 24, bottom: 'var(--toast-bottom, 24px)' }}
          mobileOffset={{ top: 16, left: 16, right: 16, bottom: 'var(--toast-bottom, 16px)' }}
          toastOptions={{
            classNames: {
              toast: '!rounded-lg !border-line !bg-surface !text-fg !shadow-overlay !font-sans',
              actionButton: '!bg-primary !text-on-primary',
              description: '!text-fg-muted',
            },
          }}
        />
      </Tooltip.Provider>
    </QueryClientProvider>
  </StrictMode>,
)
