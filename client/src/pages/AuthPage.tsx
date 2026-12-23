import { Cloud, Layers, ShieldCheck, Zap } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { TextInput } from '../components/ui/TextInput'
import { useAuth } from '../context/authContext'
import { useAction } from '../hooks/useAction'
import { MIN_PASSWORD_CHARS, passwordProblem } from '../utils/password'

type Mode = 'login' | 'signup'

const FEATURES = [
  { icon: Layers, text: 'Files split into 1 MB chunks, two copies each' },
  { icon: ShieldCheck, text: 'Checksums catch and repair corrupted data' },
  { icon: Zap, text: 'Keeps serving when a storage node goes down' },
]

/** Log in, or create an account (username, email, mobile number, password) and log straight in. */
export function AuthPage() {
  const { login, signUp } = useAuth()
  const action = useAction()
  const [mode, setMode] = useState<Mode>('login')
  const [form, setForm] = useState({ login: '', username: '', email: '', phone: '', password: '' })

  const field = (name: keyof typeof form) => ({
    name,
    value: form[name],
    onChange: (e: { target: { value: string } }) => setForm((f) => ({ ...f, [name]: e.target.value })),
  })

  const problem = mode === 'signup' ? passwordProblem(form.password, form.username, form.email) : null

  const submit = (event: FormEvent) => {
    event.preventDefault()
    action.run(() => mode === 'login'
      ? login(form.login.trim(), form.password)
      : signUp({ username: form.username.trim(), email: form.email.trim(), phone: form.phone.trim(),
          password: form.password }))
  }

  const tab = (m: Mode, label: string) => (
    <button type="button" onClick={() => { setMode(m); action.setError(null) }}
      className={`flex-1 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
        mode === m ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'}`}>
      {label}
    </button>
  )

  return (
    <main className="grid min-h-screen lg:grid-cols-2">
      <section className="relative hidden flex-col justify-between overflow-hidden bg-gradient-to-br from-sky-400 via-blue-500 to-indigo-600 p-12 text-white lg:flex">
        <div className="absolute -top-24 -right-24 size-96 rounded-full bg-white/10 blur-3xl" />
        <div className="flex items-center gap-2 text-lg font-semibold"><Cloud className="size-6" /> Stratus</div>
        <div className="relative">
          <h1 className="text-4xl font-semibold leading-tight tracking-tight">Distributed object storage,<br />simple as a drive.</h1>
          <ul className="mt-8 space-y-3">
            {FEATURES.map(({ icon: Icon, text }) => (
              <li key={text} className="flex items-center gap-3 text-sm text-blue-50">
                <span className="rounded-lg bg-white/15 p-1.5"><Icon className="size-4" /></span>{text}
              </li>
            ))}
          </ul>
        </div>
        <p className="text-xs text-blue-100">Mini Distributed Cloud Object Store</p>
      </section>

      <section className="flex items-center justify-center p-6">
        <form onSubmit={submit}
          className="flex w-full max-w-sm flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-7 shadow-xl shadow-blue-100/50">
          <div>
            <h2 className="text-lg font-semibold text-slate-900">{mode === 'login' ? 'Welcome back' : 'Create your account'}</h2>
            <p className="text-sm text-slate-500">
              {mode === 'login' ? 'Log in to manage your files.' : 'Get a personal bucket to start storing files.'}
            </p>
          </div>
          <div className="flex gap-1 rounded-xl bg-slate-100 p-1">
            {tab('login', 'Log in')}{tab('signup', 'Create account')}
          </div>

          {mode === 'login' ? (
            <TextInput label="Username or email" autoComplete="username" required {...field('login')} />
          ) : (
            <>
              <TextInput label="Username" autoComplete="username" required minLength={3} maxLength={32}
                pattern="[A-Za-z0-9_.\-]{3,32}" title="3-32 characters: letters, digits, _ . -" {...field('username')} />
              <TextInput label="Email" type="email" autoComplete="email" required {...field('email')} />
              <TextInput label="Mobile number" type="tel" autoComplete="tel" required placeholder="+91 98765 43210"
                pattern="\+?[0-9\s()\-]{7,20}" title="7-15 digits, optional + country code" {...field('phone')} />
            </>
          )}
          <TextInput label="Password" type="password" required minLength={mode === 'signup' ? MIN_PASSWORD_CHARS : undefined}
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'} {...field('password')} />
          {mode === 'signup' && (
            <p className={`-mt-2 text-xs ${form.password && problem ? 'text-rose-600' : form.password ? 'text-emerald-600' : 'text-slate-500'}`}>
              {form.password && problem ? problem : `At least ${MIN_PASSWORD_CHARS} characters, not your username or email`}
            </p>
          )}

          <Alert error={action.error} />
          <Button type="submit" disabled={action.busy || !!problem}>
            {action.busy ? 'Please wait…' : mode === 'login' ? 'Log in' : 'Create account'}
          </Button>
        </form>
      </section>
    </main>
  )
}
