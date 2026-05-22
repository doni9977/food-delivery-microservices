import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Home, CheckCircle, Circle, MessageCircle } from 'lucide-react'
import { getOrderById } from '../../shared/api/services/orders'
import { getPaymentByOrder } from '../../shared/api/services/payments'

const STEPS = [
  { id: 0, label: 'Заказ принят', desc: 'Ресторан подтвердил заказ' },
  { id: 1, label: 'Готовится', desc: 'Повара приступили к работе' },
  { id: 2, label: 'В пути', desc: 'Курьер забрал заказ' },
]

export default function Tracking() {
  const navigate = useNavigate()
  const { orderId } = useParams<{ orderId: string }>()
  const [orderStatus, setOrderStatus] = useState('')
  const [isPaid, setIsPaid] = useState(false)

  const fetchOrderStatus = async () => {
    if (!orderId) return
    const [orderRes, paymentRes] = await Promise.all([
      getOrderById(orderId),
      getPaymentByOrder(orderId),
    ])
    const statusValue = orderRes?.status ?? orderRes?.order?.status ?? ''
    const paymentStatus = paymentRes?.status ?? paymentRes?.payment?.status ?? ''
    setOrderStatus(String(statusValue))
    setIsPaid(String(paymentStatus).toUpperCase() === 'PAID')
  }

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active) return
      try {
        await fetchOrderStatus()
      } catch {
        return
      }
    }
    run()
    const interval = setInterval(run, 7000)
    return () => {
      active = false
      clearInterval(interval)
    }
  }, [orderId])

  const step = useMemo(() => {
    const normalized = orderStatus.toUpperCase()
    if (normalized === 'DELIVERED') return 2
    if (normalized === 'ON_THE_WAY') return 2
    if (normalized === 'COOKING') return 1
    if (normalized === 'ACCEPTED') return 0
    return 0
  }, [orderStatus])

  const progress = ((step + 1) / STEPS.length) * 100

  const eta = new Date(Date.now() + 28 * 60_000).toLocaleTimeString('ru-RU', {
    hour: '2-digit',
    minute: '2-digit',
  })

  return (
    <div className="min-h-screen flex items-center justify-center px-4 py-10" style={{ background: 'var(--bg)' }}>
      <div className="w-full max-w-md">
        <div className="bg-white rounded-2xl overflow-hidden" style={{ border: '1px solid var(--border)', boxShadow: 'var(--shadow-md)' }}>
          <div className="h-44 flex items-center justify-center text-6xl bg-gradient-to-br from-green-100 via-emerald-100 to-teal-100 relative">
            <span
              className="transition-transform duration-700"
              style={{ transform: step === 2 ? 'translateX(12px)' : 'translateX(0)' }}
            >
              🛵
            </span>
            <span className="absolute inset-0 flex items-center justify-center pointer-events-none">
              <span
                className="w-20 h-20 rounded-full animate-ping opacity-20"
                style={{ background: 'var(--green)' }}
              />
            </span>
          </div>

          <div className="p-6">
            <div className="text-center mb-6">
              <h1 className="font-bold text-xl">{isPaid ? 'Заказ успешно оплачен!' : 'Ожидаем подтверждение оплаты'}</h1>
              <p className="mt-1 text-sm" style={{ color: 'var(--muted)' }}>
                Ожидаемое время доставки: <span className="font-semibold" style={{ color: 'var(--text)' }}>~{eta}</span>
              </p>
              {orderId && (
                <p className="mt-1 text-xs" style={{ color: 'var(--muted)' }}>
                  № {orderId}
                </p>
              )}
            </div>
            <div className="h-1.5 rounded-full mb-5 overflow-hidden" style={{ background: 'var(--border)' }}>
              <div
                className="h-full rounded-full transition-all duration-700"
                style={{ width: `${progress}%`, background: 'var(--green)' }}
              />
            </div>
            <div className="space-y-3">
              {STEPS.map((s, idx) => {
                const done = idx <= step
                const active = idx === step
                return (
                  <div
                    key={s.id}
                    className="flex items-center gap-3 rounded-xl px-4 py-3 transition-all duration-500"
                    style={
                      done
                        ? { background: 'var(--green-light)', border: '1px solid rgba(0,185,86,0.2)' }
                        : { background: 'var(--bg)', border: '1px solid var(--border)', opacity: 0.5 }
                    }
                  >
                    {done ? (
                      <CheckCircle size={20} style={{ color: 'var(--green)', flexShrink: 0 }} />
                    ) : (
                      <Circle size={20} style={{ color: 'var(--border)', flexShrink: 0 }} />
                    )}
                    <div className="flex-1">
                      <p className="text-sm font-semibold">{s.label}</p>
                      <p className="text-xs mt-0.5" style={{ color: 'var(--muted)' }}>{s.desc}</p>
                    </div>
                    {active && (
                      <span className="text-xs font-semibold px-2 py-0.5 rounded-full animate-pulse" style={{ background: 'var(--green)', color: '#fff' }}>
                        Сейчас
                      </span>
                    )}
                  </div>
                )
              })}
            </div>

            <div className="mt-4 rounded-xl px-4 py-3 flex items-center justify-between text-sm" style={{ background: 'var(--bg)', border: '1px solid var(--border)' }}>
              <span style={{ color: 'var(--muted)' }}>Ориентировочно к</span>
              <span className="font-bold text-base">{eta}</span>
            </div>
            <div className="mt-5 flex gap-3">
              <button
                onClick={() => navigate('/')}
                className="flex-1 flex items-center justify-center gap-2 py-3 rounded-xl text-white text-sm font-bold transition-opacity hover:opacity-90"
                style={{ background: 'var(--green)' }}
              >
                <Home size={15} />
                На главную
              </button>
              <button
                className="flex-1 flex items-center justify-center gap-2 py-3 rounded-xl text-sm font-semibold transition-colors hover:bg-gray-100"
                style={{ background: 'var(--bg)', border: '1px solid var(--border)', color: 'var(--text)' }}
              >
                <MessageCircle size={15} />
                Поддержка
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
