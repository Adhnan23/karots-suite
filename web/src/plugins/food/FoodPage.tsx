import { useNavigate } from '@tanstack/react-router'
import { PageHead } from '@/components/admin/PageHead'
import { KitchenSetup } from './KitchenSetup'
import { Menu } from './Menu'
import { Review } from './Review'
import { CHIP } from './ui'

/** Apps → Food: the kitchen review (/admin/x/food), the Menu (…/menu) and Kitchen setup (…/setup). */
export function FoodPage({ path }: { path: string }) {
  const tab = path === 'setup' || path === 'menu' ? path : 'review'
  const go = useNavigate()
  const to = (_splat: string) => void go({ to: '/admin/x/$key/$', params: { key: 'food', _splat } })
  return (
    <>
      <PageHead title="Food" sub="What went to the kitchen against what the sales say it should have used." />
      <div className="mb-3 flex gap-1.5 overflow-x-auto">
        <button type="button" aria-pressed={tab === 'review'} className={CHIP} onClick={() => to('')}>Kitchen review</button>
        <button type="button" aria-pressed={tab === 'menu'} className={CHIP} onClick={() => to('menu')}>Menu</button>
        <button type="button" aria-pressed={tab === 'setup'} className={CHIP} onClick={() => to('setup')}>Kitchen setup</button>
      </div>
      {tab === 'setup' ? <KitchenSetup /> : tab === 'menu' ? <Menu /> : <Review />}
    </>
  )
}
