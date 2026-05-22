import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowLeft, MapPin, Clock, LogOut, Eye, EyeOff, ChevronRight, Plus, X, Loader2, Trash2 } from 'lucide-react'
import axios from 'axios'
import { useAuth } from '../shared/store/useAuth'
import { login, register } from '../shared/api/services/auth'
import { listAddresses, addAddress, deleteAddress, type AddressDto } from '../shared/api/services/users'
import { listUserOrders, type OrderDto } from '../shared/api/services/orders'

function AuthForm() {
  const { setAuth } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [showPass, setShowPass] = useState(false)
  const [form, setForm] = useState({ name: '', email: '', password: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const setField = (key: string, val: string) => setForm((f) => ({ ...f, [key]: val }))

  const getErrorMessage = (err: unknown): string => {
    if (axios.isAxiosError(err)) {
      const data = err.response?.data
      if (data && typeof data === 'object' && 'error' in data) {
        return String((data as { error?: string }).error ?? err.message)
      }
      if (typeof data === 'string') return data
      if (err.message) return err.message
    }
    return 'Не удалось выполнить запрос'
  }

  const handleSubmit = async (e: React.SyntheticEvent) => {
    e.preventDefault()
    if (!form.email.trim()) { setError('Введите email'); return }
    if (form.password.length < 4) { setError('Пароль минимум 4 символа'); return }
    if (mode === 'register' && !form.name.trim()) { setError('Введите имя'); return }
    setError('')
    setLoading(true)
    try {
      if (mode === 'login') {
        const response = await login({ email: form.email.trim(), password: form.password })
        if (!response.access_token) { setError('Не удалось получить токен'); return }
        const rawId = response.access_token.replace(/^token-/, '').trim()
        if (!rawId || !/^\d+$/.test(rawId)) {
          setError('Не удалось определить ID пользователя из токена')
          return
        }
        const name = form.email.split('@')[0] || 'Пользователь'
        setAuth(response.access_token, { id: rawId, name, email: form.email.trim() })
        navigate('/')
      } else {
        const response = await register({
          email: form.email.trim(),
          password: form.password,
          name: form.name.trim(),
        })
        const rawId = String(response.user_id ?? '').trim()
        if (!rawId || !/^\d+$/.test(rawId)) {
          setError('Не удалось получить ID пользователя после регистрации')
          return
        }
        const token = response.access_token ?? ''
        const name = form.name.trim() || form.email.split('@')[0] || 'Пользователь'
        setAuth(token, { id: rawId, name, email: form.email.trim() })
        navigate('/')
      }
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="w-full max-w-sm mx-auto">
      <div className="flex flex-col items-center mb-8">
        <div className="w-16 h-16 rounded-2xl flex items-center justify-center mb-4 text-white font-black text-xl" style={{ background: 'var(--green)' }}>
          QE
        </div>
        <h1 className="font-bold text-2xl">{mode === 'login' ? 'Вход в аккаунт' : 'Регистрация'}</h1>
        <p className="mt-1 text-sm text-center" style={{ color: 'var(--muted)' }}>
          {mode === 'login' ? 'Войдите, чтобы сделать заказ' : 'Создайте аккаунт для удобных заказов'}
        </p>
      </div>

      <form onSubmit={handleSubmit} className="bg-white rounded-2xl p-6 space-y-3" style={{ border: '1px solid var(--border)' }}>
        {mode === 'register' && (
          <Field label="Имя" placeholder="Иван Иванов" value={form.name} onChange={(v) => setField('name', v)} />
        )}
        <Field label="Email" placeholder="mail@example.com" value={form.email} onChange={(v) => setField('email', v)} />
        <div>
          <label className="block text-xs font-semibold mb-1.5 uppercase tracking-wide" style={{ color: 'var(--muted)' }}>Пароль</label>
          <div className="relative">
            <input
              type={showPass ? 'text' : 'password'}
              className="w-full rounded-xl px-4 py-3 pr-11 text-sm outline-none transition-colors"
              style={{ border: '1.5px solid var(--border)' }}
              onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
              onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
              placeholder="••••••••"
              value={form.password}
              onChange={(e) => setField('password', e.target.value)}
            />
            <button
              type="button"
              onClick={() => setShowPass((v) => !v)}
              className="absolute right-3 top-1/2 -translate-y-1/2"
              style={{ color: 'var(--muted)' }}
            >
              {showPass ? <EyeOff size={16} /> : <Eye size={16} />}
            </button>
          </div>
        </div>

        {error && <p className="text-xs" style={{ color: '#E53935' }}>{error}</p>}

        <button
          type="submit"
          disabled={loading}
          className="w-full rounded-xl py-3.5 text-sm font-bold text-white transition-opacity hover:opacity-90 disabled:opacity-60"
          style={{ background: 'var(--green)' }}
        >
          {loading ? 'Подождите...' : mode === 'login' ? 'Войти' : 'Создать аккаунт'}
        </button>
      </form>

      <button
        onClick={() => setMode((m) => (m === 'login' ? 'register' : 'login'))}
        className="mt-4 w-full text-center text-sm transition-colors hover:opacity-80"
        style={{ color: 'var(--green)' }}
      >
        {mode === 'login' ? 'Нет аккаунта? Зарегистрироваться →' : '← Войти в существующий аккаунт'}
      </button>
    </div>
  )
}

function Field({
  label,
  placeholder,
  value,
  onChange,
}: {
  label: string
  placeholder: string
  value: string
  onChange: (v: string) => void
}) {
  return (
    <div>
      <label className="block text-xs font-semibold mb-1.5 uppercase tracking-wide" style={{ color: 'var(--muted)' }}>
        {label}
      </label>
      <input
        className="w-full rounded-xl px-4 py-3 text-sm outline-none transition-colors"
        style={{ border: '1.5px solid var(--border)' }}
        onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
        onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  )
}

const STATUS_LABELS: Record<string, string> = {
  CREATED: 'Создан',
  ACCEPTED: 'Принят',
  COOKING: 'Готовится',
  ON_THE_WAY: 'В пути',
  DELIVERED: 'Доставлен',
  CANCELLED: 'Отменён',
}

function statusStyle(status: string): React.CSSProperties {
  if (status === 'DELIVERED') return { background: 'var(--green-light)', color: 'var(--green-dark)' }
  if (status === 'CANCELLED') return { background: '#FFEBEE', color: '#E53935' }
  return { background: '#FFF8E1', color: '#F57F17' }
}

function ProfileDashboard() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const displayName = user?.name ?? user?.email ?? 'Пользователь'

  const [addresses, setAddresses] = useState<AddressDto[]>([])
  const [addrLoading, setAddrLoading] = useState(false)
  const [addrError, setAddrError] = useState('')
  const [addingAddr, setAddingAddr] = useState(false)
  const [newAddr, setNewAddr] = useState('')
  const [addrSaving, setAddrSaving] = useState(false)

  const [orders, setOrders] = useState<OrderDto[]>([])
  const [ordersLoading, setOrdersLoading] = useState(false)
  const [ordersError, setOrdersError] = useState('')

  const userId = user?.id ?? ''

  useEffect(() => {
    if (!userId) return
    setAddrLoading(true)
    setAddrError('')
    listAddresses(userId)
      .then((data) => setAddresses(Array.isArray(data.addresses) ? data.addresses : []))
      .catch((err: unknown) => {
        setAddrError(err instanceof Error ? err.message : 'Ошибка загрузки адресов')
        setAddresses([])
      })
      .finally(() => setAddrLoading(false))
  }, [userId])

  useEffect(() => {
    if (!userId) return
    setOrdersLoading(true)
    setOrdersError('')
    listUserOrders(userId)
      .then((data) => setOrders(Array.isArray(data.orders) ? data.orders : []))
      .catch((err: unknown) => {
        setOrdersError(err instanceof Error ? err.message : 'Ошибка загрузки заказов')
        setOrders([])
      })
      .finally(() => setOrdersLoading(false))
  }, [userId])

  const handleAddAddress = async () => {
    if (!newAddr.trim() || !userId) return
    setAddrSaving(true)
    try {
      await addAddress(userId, newAddr.trim())
      const data = await listAddresses(userId)
      setAddresses(Array.isArray(data.addresses) ? data.addresses : [])
      setNewAddr('')
      setAddingAddr(false)
    } catch {
    } finally {
      setAddrSaving(false)
    }
  }

  const handleDeleteAddress = async (addrId: string) => {
    if (!addrId) return
    try {
      await deleteAddress(addrId)
      setAddresses((prev) => prev.filter((a) => a.id !== addrId))
    } catch {
    }
  }

  const safeSlice = (str: string | undefined | null, len: number): string => {
    if (!str) return 'N/A'
    return str.length > len ? str.slice(0, len) : str
  }

  return (
    <div className="space-y-4">

      <div className="bg-white rounded-2xl p-5 flex items-center gap-4" style={{ border: '1px solid var(--border)' }}>
        <div
          className="w-14 h-14 rounded-2xl flex items-center justify-center font-black text-xl text-white flex-shrink-0"
          style={{ background: 'linear-gradient(135deg, #00B956 0%, #009445 100%)' }}
        >
          {displayName.charAt(0).toUpperCase()}
        </div>
        <div className="flex-1 min-w-0">
          <p className="font-bold text-base truncate">{displayName}</p>
          <p className="text-sm truncate mt-0.5" style={{ color: 'var(--muted)' }}>{user?.email ?? ''}</p>
        </div>
        <button
          onClick={() => { logout(); navigate('/') }}
          className="flex items-center gap-1.5 px-3 py-2 rounded-xl text-xs font-semibold transition-colors hover:bg-red-50"
          style={{ color: '#E53935', border: '1px solid #FFCDD2' }}
        >
          <LogOut size={13} />
          Выйти
        </button>
      </div>

      <div className="bg-white rounded-2xl overflow-hidden" style={{ border: '1px solid var(--border)' }}>
        <div className="px-5 pt-5 pb-3 flex items-center justify-between">
          <div className="flex items-center gap-2">
            <MapPin size={16} style={{ color: 'var(--green)' }} />
            <h2 className="font-bold text-base">Мои адреса</h2>
          </div>
          <button
            onClick={() => setAddingAddr((v) => !v)}
            className="flex items-center gap-1 text-xs font-semibold"
            style={{ color: 'var(--green)' }}
          >
            {addingAddr ? <X size={13} /> : <Plus size={13} />}
            {addingAddr ? 'Отмена' : 'Добавить'}
          </button>
        </div>

        {addingAddr && (
          <div className="px-5 pb-3 flex gap-2" style={{ borderTop: '1px solid var(--border)' }}>
            <input
              autoFocus
              className="flex-1 rounded-xl px-3 py-2.5 text-sm outline-none mt-3"
              style={{ border: '1.5px solid var(--border)' }}
              onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
              onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
              placeholder="Улица, дом, квартира"
              value={newAddr}
              onChange={(e) => setNewAddr(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') handleAddAddress() }}
            />
            <button
              onClick={handleAddAddress}
              disabled={addrSaving || !newAddr.trim()}
              className="mt-3 px-4 py-2.5 rounded-xl text-sm font-semibold text-white disabled:opacity-50 flex items-center justify-center"
              style={{ background: 'var(--green)' }}
            >
              {addrSaving ? <Loader2 size={14} className="animate-spin" /> : 'OK'}
            </button>
          </div>
        )}

        {addrLoading ? (
          <div className="flex items-center justify-center py-6" style={{ borderTop: '1px solid var(--border)' }}>
            <Loader2 size={18} className="animate-spin" style={{ color: 'var(--muted)' }} />
          </div>
        ) : addrError ? (
          <p className="px-5 py-4 text-sm" style={{ borderTop: '1px solid var(--border)', color: '#E53935' }}>
            {addrError}
          </p>
        ) : addresses.length === 0 && !addingAddr ? (
          <p className="px-5 py-4 text-sm" style={{ borderTop: '1px solid var(--border)', color: 'var(--muted)' }}>
            Нет сохранённых адресов
          </p>
        ) : (
          addresses.map((addr, idx) => (
            <div
              key={addr?.id ?? idx}
              className="flex items-center gap-3 px-5 py-3.5"
              style={{ borderTop: '1px solid var(--border)' }}
            >
              <div
                className="w-9 h-9 rounded-xl flex items-center justify-center flex-shrink-0 text-sm"
                style={{ background: 'var(--green-light)', color: 'var(--green)' }}
              >
                📍
              </div>
              <div className="flex-1 min-w-0">
                <p className="text-sm truncate">{addr?.address ?? '—'}</p>
                {addr?.is_default && (
                  <p className="text-xs mt-0.5 font-semibold" style={{ color: 'var(--green)' }}>Основной</p>
                )}
              </div>
              <div className="flex items-center gap-2">
                <ChevronRight size={16} style={{ color: 'var(--border)', flexShrink: 0 }} />
                <button
                  onClick={() => handleDeleteAddress(addr?.id ?? '')}
                  className="w-7 h-7 flex items-center justify-center rounded-full hover:bg-red-50"
                  style={{ color: '#E53935' }}
                >
                  <Trash2 size={13} />
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      <div className="bg-white rounded-2xl overflow-hidden" style={{ border: '1px solid var(--border)' }}>
        <div className="px-5 pt-5 pb-3 flex items-center gap-2">
          <Clock size={16} style={{ color: 'var(--green)' }} />
          <h2 className="font-bold text-base">История заказов</h2>
        </div>

        {ordersLoading ? (
          <div className="flex items-center justify-center py-6" style={{ borderTop: '1px solid var(--border)' }}>
            <Loader2 size={18} className="animate-spin" style={{ color: 'var(--muted)' }} />
          </div>
        ) : ordersError ? (
          <p className="px-5 py-4 text-sm" style={{ borderTop: '1px solid var(--border)', color: '#E53935' }}>
            {ordersError}
          </p>
        ) : orders.length === 0 ? (
          <p className="px-5 py-4 text-sm" style={{ borderTop: '1px solid var(--border)', color: 'var(--muted)' }}>
            История заказов пуста
          </p>
        ) : (
          orders.map((order, idx) => {
            const orderId = order?.id ?? ''
            const status = order?.status ?? ''
            const restaurantId = order?.restaurant_id ?? ''
            return (
              <div key={orderId || idx} className="px-5 py-4" style={{ borderTop: '1px solid var(--border)' }}>
                <div className="flex items-start justify-between gap-3">
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-bold truncate">
                      Заказ #{safeSlice(orderId, 8)}
                    </p>
                    <p className="text-xs mt-0.5 truncate" style={{ color: 'var(--muted)' }}>
                      Ресторан #{restaurantId || '—'}
                    </p>
                  </div>
                  <div className="text-right flex-shrink-0">
                    <span
                      className="inline-block px-2 py-0.5 rounded-full text-xs font-semibold"
                      style={statusStyle(status)}
                    >
                      {STATUS_LABELS[status] ?? status ?? '—'}
                    </span>
                  </div>
                </div>
                {orderId && (
                  <button
                    onClick={() => navigate(`/tracking/${orderId}`)}
                    className="mt-3 w-full rounded-xl py-2 text-xs font-semibold transition-colors hover:bg-gray-100"
                    style={{ border: '1px solid var(--border)', color: 'var(--text)' }}
                  >
                    Отследить заказ
                  </button>
                )}
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}

export default function Profile() {
  const navigate = useNavigate()
  const { user } = useAuth()

  return (
    <div className="min-h-screen" style={{ background: 'var(--bg)' }}>
      <header
        className="sticky top-0 z-40 bg-white"
        style={{ borderBottom: '1px solid var(--border)', boxShadow: 'var(--shadow-sm)' }}
      >
        <div className="max-w-3xl mx-auto px-4 sm:px-6 h-14 flex items-center gap-3">
          <button
            onClick={() => navigate('/')}
            className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-gray-100"
          >
            <ArrowLeft size={18} />
          </button>
          <span className="font-bold text-base">
            {user ? 'Мой профиль' : 'Войти / Зарегистрироваться'}
          </span>
        </div>
      </header>

      <main className="max-w-3xl mx-auto px-4 sm:px-6 py-6">
        {user ? <ProfileDashboard /> : <AuthForm />}
      </main>
    </div>
  )
}
