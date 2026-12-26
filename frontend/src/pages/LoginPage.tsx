import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { BiEnvelope, BiHide, BiLockAlt, BiShow } from 'react-icons/bi'
import { Alert, Button, Card, Input } from '../components/ui'
import { useLoginForm } from '../hooks/useAuthForm'

interface LoginLocationState {
  from?: string
  registeredEmail?: string
  successMessage?: string
}

export function LoginPage() {
  const location = useLocation()
  const locationState = (location.state as LoginLocationState | null) ?? null
  const { loading, error, fieldErrors, submitLogin } = useLoginForm()

  const [email, setEmail] = useState(locationState?.registeredEmail ?? '')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void submitLogin({ email, password }, locationState?.from || '/')
  }

  return (
    <main className="flex min-h-dvh items-center justify-center px-4 py-8 sm:px-6">
      <div className="w-full max-w-md space-y-6">
        <header className="space-y-3 text-center">
          <div className="inline-flex items-center gap-2.5">
            <img
              src="/logo-gofinance.png"
              alt="Logo GoFinance"
              width={44}
              height={44}
              className="h-11 w-11 rounded-2xl object-contain"
            />
            <span className="text-xl font-extrabold tracking-tight text-ink">GoFinance</span>
          </div>
          <div className="space-y-1">
            <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
              Masuk ke GoFinance
            </h1>
            <p className="text-sm text-ink-secondary">
              Pantau jatah harian dan pertumbuhan tabunganmu dengan tenang.
            </p>
          </div>
        </header>

        <Card variant="default" size="sm" className="p-5">
          <form onSubmit={handleSubmit} className="space-y-3.5" noValidate>
            {locationState?.successMessage && !error ? (
              <Alert variant="success" size="sm" message={locationState.successMessage} />
            ) : null}

            {error ? <Alert variant="danger" size="sm" message={error} /> : null}

            <Input
              label="Alamat Email"
              name="email"
              type="email"
              size="sm"
              autoComplete="email"
              placeholder="nama@email.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              error={fieldErrors.email}
              disabled={loading}
              leftIcon={<BiEnvelope className="h-4 w-4" />}
              required
            />

            <Input
              label="Password"
              name="password"
              size="sm"
              type={showPassword ? 'text' : 'password'}
              autoComplete="current-password"
              placeholder="Masukkan password akun"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              error={fieldErrors.password}
              disabled={loading}
              leftIcon={<BiLockAlt className="h-4 w-4" />}
              rightSlot={
                <button
                  type="button"
                  onClick={() => setShowPassword((prev) => !prev)}
                  aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                  className="inline-flex min-h-9 min-w-9 items-center justify-center rounded-xl text-ink-secondary hover:bg-[#e0f2fe] hover:text-ink"
                >
                  {showPassword ? (
                    <BiHide className="h-5 w-5" aria-hidden="true" />
                  ) : (
                    <BiShow className="h-5 w-5" aria-hidden="true" />
                  )}
                </button>
              }
              required
            />

            <div className="pt-1">
              <Button type="submit" variant="primary" size="sm" fullWidth loading={loading}>
                Masuk
              </Button>
            </div>
          </form>

          <div className="mt-5 border-t border-border-subtle pt-4 text-center text-sm text-ink-secondary">
            Belum punya akun?{' '}
            <Link
              to="/register"
              className="font-bold text-brand underline-offset-4 hover:underline"
            >
              Daftar sekarang
            </Link>
          </div>
        </Card>
      </div>
    </main>
  )
}
