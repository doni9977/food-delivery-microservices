import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { MapPin, Search, ChevronDown, Clock, Star, User, ShoppingBag, X } from 'lucide-react'
import { useCart } from '../shared/store/useCart'
import { promos, categories } from '../shared/data/mockData'
import { getRestaurants, searchRestaurants, type RestaurantDto } from '../shared/api/services/restaurants'

export default function Home() {
  const navigate = useNavigate()
  const { items } = useCart()
  const [restaurants, setRestaurants] = useState<RestaurantDto[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [activeCategory, setActiveCategory] = useState<string | null>(null)
  const [addressOpen, setAddressOpen] = useState(false)
  const [addressDraft, setAddressDraft] = useState('')
  const [confirmedAddress, setConfirmedAddress] = useState('Укажите адрес')

  const totalPrice = items.reduce((s, i) => s + i.price * i.quantity, 0)
  const totalCount = items.reduce((s, i) => s + i.quantity, 0)
  useEffect(() => {
    let active = true
    const query = searchQuery.trim()
    setIsLoading(true)
    const timer = setTimeout(async () => {
      try {
        const data = query
          ? await searchRestaurants(query)
          : await getRestaurants(12, 0)
        if (active) setRestaurants(data.restaurants ?? [])
      } catch {
        if (active) setRestaurants([])
      } finally {
        if (active) setIsLoading(false)
      }
    }, 350)
    return () => {
      active = false
      clearTimeout(timer)
    }
  }, [searchQuery])

  const uiRestaurants = restaurants.map((r, index) => {
    const idValue = Number(r.id)
    const category = categories[index % categories.length]?.label ?? 'Другое'
    const hue = (idValue * 37) % 360
    const accent = `linear-gradient(135deg, hsl(${hue} 70% 80%), hsl(${(hue + 20) % 360} 70% 70%))`
    const etaBase = 20 + (idValue % 20)
    const eta = `${etaBase}-${etaBase + 10} мин`
    const imageUrl = `https://picsum.photos/seed/restaurant-${idValue}/600/400`
    return { ...r, category, accent, eta, imageUrl }
  })

  const filtered = activeCategory
    ? uiRestaurants.filter((r) => r.category === activeCategory)
    : uiRestaurants

  const confirmAddress = () => {
    if (addressDraft.trim()) setConfirmedAddress(addressDraft.trim())
    setAddressOpen(false)
  }

  return (
    <div className="min-h-screen bg-[#F6F6F6] text-[#1A1A1A]">
      <header className="sticky top-0 z-40 bg-white border-b border-[#EBEBEB] shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 h-16 flex items-center gap-4">
          <button onClick={() => navigate('/')} className="flex items-center gap-2 flex-shrink-0">
            <div className="w-9 h-9 rounded-xl flex items-center justify-center text-white text-sm font-black bg-[#00B956]">
              QE
            </div>
            <span className="font-bold text-lg text-[#1A1A1A] hidden sm:block">Qolda Eda</span>
          </button>
          <button
            onClick={() => setAddressOpen(true)}
            className="flex items-center gap-2 rounded-xl px-3 py-2 border border-[#EBEBEB] hover:bg-gray-50 transition-colors max-w-xs"
          >
            <MapPin size={15} className="text-[#00B956] flex-shrink-0" />
            <span className={`text-sm font-medium truncate max-w-[180px] ${confirmedAddress === 'Укажите адрес' ? 'text-[#9B9B9B]' : 'text-[#1A1A1A]'}`}>
              {confirmedAddress}
            </span>
            <ChevronDown size={13} className="text-[#9B9B9B] flex-shrink-0" />
          </button>

          <div className="flex-1" />
          <div className="hidden md:block">
            <input
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Поиск ресторанов"
              className="w-72 rounded-xl px-4 py-2.5 text-sm border border-[#EBEBEB] outline-none focus:border-[#00B956] transition-colors"
            />
          </div>
          <button className="w-10 h-10 rounded-full flex items-center justify-center hover:bg-gray-100 transition-colors text-[#1A1A1A]">
            <Search size={18} />
          </button>
          <button onClick={() => navigate('/profile')} className="w-10 h-10 rounded-full flex items-center justify-center hover:bg-gray-100 transition-colors text-[#1A1A1A]">
            <User size={18} />
          </button>
          {totalCount > 0 && (
            <button
              onClick={() => navigate('/checkout')}
              className="hidden sm:flex items-center gap-2 px-4 py-2 rounded-xl bg-[#1A1A1A] text-white text-sm font-semibold hover:opacity-90 transition-opacity"
            >
              <ShoppingBag size={15} />
              {totalCount}
            </button>
          )}
        </div>
      </header>
      {addressOpen && (
        <div
          className="fixed inset-0 z-50 flex items-start justify-center pt-20 px-4 bg-black/40"
          onClick={() => setAddressOpen(false)}
        >
          <div
            className="w-full max-w-md bg-white rounded-2xl p-5 shadow-xl border border-[#EBEBEB]"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between mb-4">
              <h3 className="font-bold text-base">Адрес доставки</h3>
              <button onClick={() => setAddressOpen(false)} className="w-8 h-8 flex items-center justify-center rounded-full hover:bg-gray-100">
                <X size={16} className="text-[#9B9B9B]" />
              </button>
            </div>
            <input
              autoFocus
              className="w-full rounded-xl px-4 py-3 text-sm border border-[#EBEBEB] outline-none focus:border-[#00B956] transition-colors"
              placeholder="Улица, дом, квартира"
              value={addressDraft}
              onChange={(e) => setAddressDraft(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && confirmAddress()}
            />
            <div className="mt-3 flex gap-2 flex-wrap">
              {['ул. Мангилик Ел, 53', 'пр. Достык, 117'].map((s) => (
                <button
                  key={s}
                  onClick={() => setAddressDraft(s)}
                  className="text-xs px-3 py-1.5 rounded-full border border-[#EBEBEB] text-[#9B9B9B] hover:bg-gray-50 transition-colors"
                >
                  {s}
                </button>
              ))}
            </div>
            <button
              onClick={confirmAddress}
              className="mt-4 w-full rounded-xl py-3 text-sm font-bold text-white bg-[#00B956] hover:opacity-90 transition-opacity"
            >
              Подтвердить адрес
            </button>
          </div>
        </div>
      )}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 pb-28">
        <div className="mt-6 flex gap-4 overflow-x-auto pb-2 scrollbar-hide">
          {promos.map((p) => (
            <div
              key={p.title}
              className="flex-shrink-0 w-72 rounded-2xl p-5 cursor-pointer select-none"
              style={{ background: p.color }}
            >
              <span className="text-3xl">{p.emoji}</span>
              <p className="mt-3 font-bold text-lg leading-tight">{p.title}</p>
              <p className="mt-1 text-sm text-black/55">{p.subtitle}</p>
            </div>
          ))}
        </div>
        <div className="mt-6 flex gap-2 overflow-x-auto pb-2 scrollbar-hide">
          <CategoryPill label="Все" active={activeCategory === null} onClick={() => setActiveCategory(null)} />
          {categories.map((c) => (
            <CategoryPill
              key={c.label}
              label={c.label}
              emoji={c.emoji}
              active={activeCategory === c.label}
              onClick={() => setActiveCategory(activeCategory === c.label ? null : c.label)}
            />
          ))}
        </div>
        <div className="mt-8 flex items-baseline gap-3">
          <h2 className="text-xl font-bold">{activeCategory ?? 'Все рестораны'}</h2>
          <span className="text-sm text-[#9B9B9B]">{filtered.length}</span>
        </div>
        {isLoading ? (
          <p className="mt-4 text-sm text-[#9B9B9B]">Загрузка ресторанов...</p>
        ) : (
          <div className="mt-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {filtered.map((r) => (
              <article
                key={r.id}
                onClick={() => navigate(`/restaurant/${r.id}`)}
                className="bg-white rounded-2xl overflow-hidden cursor-pointer border border-[#EBEBEB] hover:shadow-md transition-shadow"
              >
                <div className="h-44 w-full relative" style={{ background: r.accent }}>
                  <img
                    src={r.imageUrl}
                    alt={r.name}
                    className="h-full w-full object-cover"
                  />
                  <div className="absolute top-3 left-3 bg-white rounded-lg px-2 py-1 flex items-center gap-1 text-xs font-bold shadow-sm">
                    <Star size={11} fill="#FFCB45" stroke="#FFCB45" />
                    {r.rating.toFixed(1)}
                  </div>
                </div>
                <div className="p-4">
                  <h3 className="font-bold text-base text-[#1A1A1A]">{r.name}</h3>
                  <p className="text-sm text-[#9B9B9B] mt-1">{r.address}</p>
                  <div className="flex items-center gap-4 mt-3 text-xs text-[#9B9B9B]">
                    <span className="flex items-center gap-1.5">
                      <Clock size={12} />
                      {r.eta}
                    </span>
                    <span>·</span>
                    <span>Доставка 500 ₸</span>
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}
      </main>
      {totalCount > 0 && (
        <button
          onClick={() => navigate('/checkout')}
          className="fixed bottom-5 left-1/2 -translate-x-1/2 w-[min(92%,500px)] flex items-center justify-between px-5 py-4 rounded-2xl bg-[#1A1A1A] text-white font-semibold hover:scale-[1.01] active:scale-[0.99] transition-transform"
          style={{ boxShadow: '0 8px 32px rgba(0,0,0,0.14)' }}
        >
          <span className="flex items-center gap-3">
            <span className="w-7 h-7 rounded-lg flex items-center justify-center text-sm font-bold bg-[#00B956] text-white">
              {totalCount}
            </span>
            <span>Перейти в корзину</span>
          </span>
          <span className="font-bold">{totalPrice.toLocaleString('ru-RU')} ₸</span>
        </button>
      )}
    </div>
  )
}

function CategoryPill({
  label,
  emoji,
  active,
  onClick,
}: {
  label: string
  emoji?: string
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      onClick={onClick}
      className={`flex-shrink-0 flex items-center gap-1.5 px-4 py-2 rounded-full text-sm font-medium border transition-colors ${
        active
          ? 'bg-[#00B956] border-[#00B956] text-white'
          : 'bg-white border-[#EBEBEB] text-[#1A1A1A] hover:border-gray-300'
      }`}
    >
      {emoji && <span className="text-base leading-none">{emoji}</span>}
      {label}
    </button>
  )
}
