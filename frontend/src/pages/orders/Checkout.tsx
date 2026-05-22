import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowLeft, MapPin, CreditCard, Loader2, Minus, Plus, Trash2 } from 'lucide-react'
import { useCart } from '../../shared/store/useCart'
import { useAuth } from '../../shared/store/useAuth'
import { createOrder, addOrderItem } from '../../shared/api/services/orders'
import { payOrder } from '../../shared/api/services/payments'

const DELIVERY_FEE = 500
const SERVICE_FEE = 100

export default function Checkout() {
  const navigate = useNavigate()
  const { items, addItem, removeItem, clearCart, restaurantId, restaurantName } = useCart()
  const { user } = useAuth()
  const [address, setAddress] = useState('')
  const [comment, setComment] = useState('')
  const [cardNumber, setCardNumber] = useState('')
  const [paying, setPaying] = useState(false)
  const [error, setError] = useState('')

  const subtotal = items.reduce((s, i) => s + i.price * i.quantity, 0)
  const total = subtotal + DELIVERY_FEE + SERVICE_FEE

  const formatCard = (value: string) => {
    const digits = value.replace(/\D/g, '').slice(0, 16)
    return digits.replace(/(.{4})/g, '$1 ').trim()
  }

  const handleCheckout = async () => {
    if (!cardNumber.replace(/\s/g, '') || cardNumber.replace(/\s/g, '').length < 12) {
      setError('Введите номер карты')
      return
    }
    setPaying(true)
    setError('')
    try {
      const orderResponse = await createOrder({
        user_id: user?.id ?? 'guest',
        restaurant_id: restaurantId ?? '',
      })
      const orderId =
        (orderResponse as { order?: { id?: string }; id?: string; order_id?: string }).order?.id ??
        (orderResponse as { id?: string }).id ??
        (orderResponse as { order_id?: string }).order_id ??
        ''

      await Promise.all(
        items.map((item) =>
          addOrderItem(orderId, {
            item_id: item.id,
            name: item.name,
            quantity: item.quantity,
            price: item.price,
          }),
        ),
      )

      await payOrder(orderId, cardNumber.replace(/\s/g, ''))

      clearCart()
      navigate(`/tracking/${orderId}`)
    } catch {
      setError('Не удалось оплатить заказ. Проверьте данные и попробуйте снова.')
    } finally {
      setPaying(false)
    }
  }

  if (items.length === 0 && !paying) {
    return (
      <div className="min-h-screen flex flex-col items-center justify-center gap-5 px-4" style={{ background: 'var(--bg)' }}>
        <div className="w-20 h-20 rounded-full flex items-center justify-center text-3xl" style={{ background: 'var(--green-light)' }}>
          🛒
        </div>
        <div className="text-center">
          <p className="font-bold text-xl">Корзина пуста</p>
          <p className="mt-1 text-sm" style={{ color: 'var(--muted)' }}>Добавьте блюда из меню ресторана</p>
        </div>
        <button onClick={() => navigate('/')} className="px-8 py-3 rounded-xl text-white font-semibold" style={{ background: 'var(--green)' }}>
          Выбрать ресторан
        </button>
      </div>
    )
  }

  return (
    <div className="min-h-screen" style={{ background: 'var(--bg)' }}>

      <header className="sticky top-0 z-40 bg-white" style={{ borderBottom: '1px solid var(--border)', boxShadow: 'var(--shadow-sm)' }}>
        <div className="max-w-5xl mx-auto px-4 sm:px-6 h-14 flex items-center gap-3">
          <button onClick={() => navigate(-1)} className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-gray-100">
            <ArrowLeft size={18} />
          </button>
          <span className="font-bold text-base">Оформление заказа</span>
        </div>
      </header>

      <main className="max-w-5xl mx-auto px-4 sm:px-6 py-6 pb-28">
        <div className="grid grid-cols-1 lg:grid-cols-[1fr_360px] gap-5">

          <div className="space-y-4">

            <section className="bg-white rounded-2xl p-5" style={{ border: '1px solid var(--border)' }}>
              <div className="flex items-center justify-between mb-4">
                <div>
                  <h2 className="font-bold text-base">Состав заказа</h2>
                  <p className="text-xs mt-0.5" style={{ color: 'var(--muted)' }}>{restaurantName}</p>
                </div>
                <button
                  onClick={() => { clearCart(); navigate('/') }}
                  className="flex items-center gap-1.5 text-xs font-medium transition-colors hover:opacity-70"
                  style={{ color: '#E53935' }}
                >
                  <Trash2 size={13} />
                  Очистить
                </button>
              </div>

              <div className="space-y-4">
                {items.map((item) => (
                  <div key={item.id} className="flex items-center gap-4">
                    <div className="flex-1">
                      <p className="text-sm font-semibold leading-snug">{item.name}</p>
                      <p className="text-xs mt-0.5" style={{ color: 'var(--muted)' }}>
                        {item.price.toLocaleString('ru-RU')} ₸ / шт.
                      </p>
                    </div>
                    <div className="flex items-center gap-2">
                      <div className="flex items-center gap-1.5 rounded-full px-1 py-1" style={{ border: '1.5px solid var(--border)' }}>
                        <button
                          onClick={() => removeItem(item.id)}
                          className="w-7 h-7 rounded-full flex items-center justify-center hover:bg-gray-100"
                        >
                          <Minus size={13} style={{ color: 'var(--muted)' }} />
                        </button>
                        <span className="min-w-[20px] text-center text-sm font-bold">{item.quantity}</span>
                        <button
                          onClick={() => addItem({ id: item.id, name: item.name, price: item.price }, restaurantId!, restaurantName)}
                          className="w-7 h-7 rounded-full flex items-center justify-center"
                          style={{ background: 'var(--green)' }}
                        >
                          <Plus size={13} color="#fff" />
                        </button>
                      </div>
                      <span className="text-sm font-bold min-w-[72px] text-right">
                        {(item.price * item.quantity).toLocaleString('ru-RU')} ₸
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </section>

            <section className="bg-white rounded-2xl p-5" style={{ border: '1px solid var(--border)' }}>
              <div className="flex items-center gap-2 mb-4">
                <MapPin size={16} style={{ color: 'var(--green)' }} />
                <h2 className="font-bold text-base">Адрес доставки</h2>
              </div>
              <input
                className="w-full rounded-xl px-4 py-3 text-sm outline-none transition-colors"
                style={{ border: '1.5px solid var(--border)', color: 'var(--text)' }}
                onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                placeholder="Улица, дом, квартира"
                value={address}
                onChange={(e) => setAddress(e.target.value)}
              />
              <div className="mt-2 grid grid-cols-3 gap-2">
                {['Подъезд', 'Этаж', 'Квартира'].map((pl) => (
                  <input
                    key={pl}
                    className="w-full rounded-xl px-3 py-2.5 text-sm outline-none"
                    style={{ border: '1.5px solid var(--border)' }}
                    onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                    onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                    placeholder={pl}
                  />
                ))}
              </div>
              <input
                className="mt-2 w-full rounded-xl px-4 py-2.5 text-sm outline-none"
                style={{ border: '1.5px solid var(--border)' }}
                onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                placeholder="Комментарий курьеру"
                value={comment}
                onChange={(e) => setComment(e.target.value)}
              />
            </section>

            <section className="bg-white rounded-2xl p-5" style={{ border: '1px solid var(--border)' }}>
              <div className="flex items-center gap-2 mb-4">
                <CreditCard size={16} style={{ color: 'var(--green)' }} />
                <h2 className="font-bold text-base">Оплата картой</h2>
              </div>
              <input
                className="w-full rounded-xl px-4 py-3 text-sm outline-none transition-colors font-mono tracking-widest"
                style={{ border: '1.5px solid var(--border)', color: 'var(--text)' }}
                onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                placeholder="0000 0000 0000 0000"
                value={cardNumber}
                onChange={(e) => setCardNumber(formatCard(e.target.value))}
                inputMode="numeric"
                maxLength={19}
              />
              <div className="mt-2 grid grid-cols-2 gap-2">
                <input
                  className="w-full rounded-xl px-4 py-2.5 text-sm outline-none"
                  style={{ border: '1.5px solid var(--border)' }}
                  onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                  onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                  placeholder="MM / YY"
                  maxLength={7}
                />
                <input
                  className="w-full rounded-xl px-4 py-2.5 text-sm outline-none"
                  style={{ border: '1.5px solid var(--border)' }}
                  onFocus={(e) => (e.target.style.borderColor = 'var(--green)')}
                  onBlur={(e) => (e.target.style.borderColor = 'var(--border)')}
                  placeholder="CVV"
                  maxLength={4}
                  inputMode="numeric"
                />
              </div>
            </section>
          </div>

          <div className="lg:sticky lg:top-20 self-start">
            <div className="bg-white rounded-2xl p-5" style={{ border: '1px solid var(--border)' }}>
              <h2 className="font-bold text-base mb-4">Итого</h2>
              <div className="space-y-2.5 text-sm" style={{ color: 'var(--muted)' }}>
                <Row label="Сумма заказа" value={`${subtotal.toLocaleString('ru-RU')} ₸`} />
                <Row label="Доставка" value={`${DELIVERY_FEE.toLocaleString('ru-RU')} ₸`} />
                <Row label="Сервисный сбор" value={`${SERVICE_FEE.toLocaleString('ru-RU')} ₸`} />
              </div>
              <div className="mt-4 pt-4 flex items-center justify-between font-bold text-base" style={{ borderTop: '1px solid var(--border)' }}>
                <span>К оплате</span>
                <span>{total.toLocaleString('ru-RU')} ₸</span>
              </div>

              {error && <p className="mt-3 text-xs" style={{ color: '#E53935' }}>{error}</p>}
              <button
                onClick={handleCheckout}
                disabled={paying}
                className="mt-4 w-full rounded-xl py-3.5 text-sm font-bold text-white flex items-center justify-center gap-2 transition-opacity hover:opacity-90 disabled:opacity-60"
                style={{ background: 'var(--green)' }}
              >
                {paying ? <><Loader2 size={16} className="animate-spin" /> Обработка…</> : `Оплатить ${total.toLocaleString('ru-RU')} ₸`}
              </button>
            </div>
          </div>
        </div>
      </main>

      <div className="lg:hidden fixed bottom-0 inset-x-0 bg-white px-4 py-3" style={{ borderTop: '1px solid var(--border)' }}>
        {error && <p className="mb-2 text-xs" style={{ color: '#E53935' }}>{error}</p>}
        <button
          onClick={handleCheckout}
          disabled={paying}
          className="w-full rounded-xl py-4 text-sm font-bold text-white flex items-center justify-center gap-2 transition-opacity hover:opacity-90 disabled:opacity-60"
          style={{ background: 'var(--green)' }}
        >
          {paying ? <><Loader2 size={16} className="animate-spin" /> Обработка…</> : `Оплатить ${total.toLocaleString('ru-RU')} ₸`}
        </button>
      </div>
    </div>
  )
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between">
      <span>{label}</span>
      <span style={{ color: 'var(--text)' }}>{value}</span>
    </div>
  )
}
