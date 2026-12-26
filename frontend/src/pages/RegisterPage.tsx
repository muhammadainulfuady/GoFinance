import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { BiEnvelope, BiHide, BiLockAlt, BiShow, BiUser, BiWallet } from 'react-icons/bi'
import { Alert, Badge, Button, Card, Input } from '../components/ui'
import { useRegisterForm } from '../hooks/useAuthForm'

export function RegisterPage() {
  const { loading, error, fieldErrors, submitRegister } = useRegisterForm()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void submitRegister({ name, email, password })
  }

  return (
    <main className="flex min-h-dvh items-center justify-center px-4 py-8 sm:px-6">
      <div className="w-full max-w-md space-y-6">
        <header className="space-y-3 text-center">
          <div className="inline-flex items-center gap-2.5">
            <span className="clay-emblem inline-flex h-11 w-11 items-center justify-center rounded-2xl text-white">
              <BiWallet className="h-5 w-5" aria-hidden="true" />
            </span>
            <span className="text-xl font-extrabold tracking-tight text-ink">GoFinance</span>
          </div>
          <div className="space-y-1">
            <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
              Buat Akun Baru
            </h1>
            <p className="text-sm text-ink-secondary">
              Pisahkan Saldo Utama, Jatah Harian, dan Tabungan dalam satu buku kas disiplin.
            </p>
          </div>
        </header>

        <Card variant="default" size="lg">
          <form onSubmit={handleSubmit} className="space-y-4" noValidate>
            {error ? <Alert variant="danger" size="sm" message={error} /> : null}

            <Input
              label="Nama Lengkap"
              name="name"
              autoComplete="name"
              placeholder="Misal: Budi Santoso"
              value={name}
              onChange={(e) => setName(e.target.value)}
              error={fieldErrors.name}
              disabled={loading}
              leftIcon={<BiUser className="h-4 w-4" />}
              required
            />

            <Input
              label="Alamat Email"
              name="email"
              type="email"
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
              type={showPassword ? 'text' : 'password'}
              autoComplete="new-password"
              placeholder="Minimal 6 karakter"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              error={fieldErrors.password}
              description="Gunakan minimal 6 karakter yang mudah kamu ingat."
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
              <Button type="submit" variant="primary" size="md" fullWidth loading={loading}>
                Daftar Akun
              </Button>
            </div>
          </form>

          <div className="mt-5 border-t border-border-subtle pt-4 text-center text-sm text-ink-secondary">
            Sudah punya akun?{' '}
            <Link
              to="/login"
              className="font-bold text-brand underline-offset-4 hover:underline"
            >
              Masuk di sini
            </Link>
          </div>
        </Card>

        <footer className="flex items-center justify-center gap-2 text-xs text-ink-secondary">
          <Badge variant="info" size="sm">
            Multi-User JWT
          </Badge>
          <span>Dompet Saldo Utama dan Tabungan diinisialisasi otomatis.</span>
        </footer>
      </div>
    </main>
  )
}
