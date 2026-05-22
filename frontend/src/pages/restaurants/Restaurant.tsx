import { useEffect, useMemo, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { ArrowLeft, Star } from 'lucide-react'
import { useCart } from '../../shared/store/useCart'
import { getRestaurantById, getRestaurantMenu, type MenuItemDto, type RestaurantDto } from '../../shared/api/services/restaurants'

export default function Restaurant() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { items, addItem } = useCart()
  const [restaurant, setRestaurant] = useState<RestaurantDto | null>(null)
  const [menu, setMenu] = useState<MenuItemDto[]>([])
  const [isLoading, setIsLoading] = useState(false)

  useEffect(() => {
    if (!id) return
    let active = true
    setIsLoading(true)
    Promise.all([getRestaurantById(id), getRestaurantMenu(id)])
      .then(([restaurantData, menuData]) => {
        if (!active) return
        setRestaurant(restaurantData.restaurant ?? null)
        setMenu(menuData.items ?? [])
      })
      .catch(() => {
        if (!active) return
        setRestaurant(null)
        setMenu([])
      })
      .finally(() => {
        if (!active) return
        setIsLoading(false)
      })
    return () => {
      active = false
    }
  }, [id])

  const totalPrice = items.reduce((s, i) => s + i.price * i.quantity, 0)
  const totalCount = items.reduce((s, i) => s + i.quantity, 0)

  const coverStyle = useMemo(() => {
    if (!restaurant) return { background: 'linear-gradient(135deg, #E8F5E9, #C8E6C9)' }
    const hue = (restaurant.id * 47) % 360
    return { background: `linear-gradient(135deg, hsl(${hue} 70% 80%), hsl(${(hue + 20) % 360} 70% 70%))` }
  }, [restaurant])

  return (
    <div className="min-h-screen" style={{ background: 'var(--bg)' }}>
      <header className="sticky top-0 z-40 bg-white" style={{ borderBottom: '1px solid var(--border)', boxShadow: 'var(--shadow-sm)' }}>
        <div className="max-w-7xl mx-auto px-4 sm:px-6 h-14 flex items-center gap-3">
          <button
            onClick={() => navigate(-1)}
            className="w-9 h-9 rounded-full flex items-center justify-center transition-colors hover:bg-gray-100"
          >
            <ArrowLeft size={18} style={{ color: 'var(--text)' }} />
          </button>
          <span className="font-bold text-base">{restaurant?.name ?? 'Ресторан'}</span>
          <div className="flex-1" />
        </div>
      </header>

      <div className="h-52 sm:h-64 w-full" style={coverStyle} />

      <div className="max-w-7xl mx-auto px-4 sm:px-6">
        <div className="bg-white rounded-2xl px-5 py-4 -mt-6 relative z-10 flex flex-wrap gap-4 items-center justify-between" style={{ border: '1px solid var(--border)', boxShadow: 'var(--shadow-sm)' }}>
          <div>
            <h1 className="font-bold text-xl">{restaurant?.name ?? 'Загрузка...'}</h1>
            <p className="text-sm mt-0.5" style={{ color: 'var(--muted)' }}>{restaurant?.address ?? ''}</p>
          </div>
          <div className="flex items-center gap-5 text-sm flex-shrink-0">
            <div className="flex items-center gap-1.5">
              <Star size={14} fill="#FFCB45" stroke="#FFCB45" />
              <span className="font-semibold">{restaurant ? restaurant.rating.toFixed(1) : '0.0'}</span>
            </div>
          </div>
        </div>
        <div className="mt-4 pb-28">
          {isLoading ? (
            <p className="text-sm" style={{ color: 'var(--muted)' }}>Загрузка меню...</p>
          ) : menu.length === 0 ? (
            <p className="text-sm" style={{ color: 'var(--muted)' }}>Меню пока пустое</p>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {menu.map((item) => {
                const weight = `${200 + (item.id % 6) * 20} г`
                const description = `Состав: ${item.name}`
                return (
                  <div
                    key={item.id}
                    className="bg-white rounded-2xl p-4 flex flex-col gap-3"
                    style={{ border: '1px solid var(--border)', boxShadow: 'var(--shadow-sm)' }}
                  >
                    <div>
                      <h3 className="font-semibold text-sm leading-snug">{item.name}</h3>
                      <p className="mt-1 text-xs" style={{ color: 'var(--muted)' }}>{description}</p>
                      <p className="mt-1 text-xs" style={{ color: 'var(--muted)' }}>{weight}</p>
                    </div>
                    <button
                      onClick={() => addItem({ id: String(item.id), name: item.name, price: item.price }, id ?? '', restaurant?.name ?? '')}
                      className="mt-auto w-full rounded-xl py-2 text-sm font-semibold text-white"
                      style={{ background: 'var(--green)' }}
                    >
                      {item.price.toLocaleString('ru-RU')} ₸
                    </button>
                  </div>
                )
              })}
            </div>
          )}
        </div>
      </div>
      {totalCount > 0 && (
        <div className="fixed bottom-0 left-0 w-full p-4 bg-white" style={{ borderTop: '1px solid var(--border)' }}>
          <button
            onClick={() => navigate('/checkout')}
            className="w-full rounded-2xl py-3 text-white font-semibold"
            style={{ background: 'var(--green)' }}
          >
            В корзину • {totalPrice.toLocaleString('ru-RU')} ₸
          </button>
        </div>
      )}
    </div>
  )
}
