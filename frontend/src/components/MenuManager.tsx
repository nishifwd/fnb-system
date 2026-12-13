import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { Coffee, FolderCog, ImagePlus, Pencil, Plus, Search, Trash2, UtensilsCrossed } from 'lucide-react'
import { api, defaultDrinkOptions, type DrinkOptions, type DrinkSize, type MenuCategory, type MenuItem } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { FilterChips } from './uistacks/filter-chips'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Switch } from './uistacks/switch'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

type Props = {
  categories: MenuCategory[]
  items: MenuItem[]
  currency: string
  onChanged: () => Promise<void>
}

const selectClass = 'h-9 w-full rounded-[12px] bg-surface px-3 text-sm text-fg shadow-[var(--shadow-control)] outline-none transition-shadow focus-visible:shadow-[0_0_0_2px_var(--select)]'
const fieldLabel = 'mb-1.5 block text-[13px] font-medium text-fg'

export function MenuManager({ categories, items, currency, onChanged }: Props) {
  const imageInputRef = useRef<HTMLInputElement>(null)
  const [categoryId, setCategoryId] = useState<number | null>(null)
  const [categoryName, setCategoryName] = useState('')
  const [categoryActive, setCategoryActive] = useState(true)
  const [itemId, setItemId] = useState<number | null>(null)
  const [itemCategoryId, setItemCategoryId] = useState('')
  const [itemName, setItemName] = useState('')
  const [itemDescription, setItemDescription] = useState('')
  const [itemImageUrl, setItemImageUrl] = useState<string | null>(null)
  const [itemImageFile, setItemImageFile] = useState<File | null>(null)
  const [itemPrice, setItemPrice] = useState('')
  const [itemAvailable, setItemAvailable] = useState(true)
  const [itemIsDrink, setItemIsDrink] = useState(false)
  const [drinkOptions, setDrinkOptions] = useState<DrinkOptions>(defaultDrinkOptions)
  const [busy, setBusy] = useState(false)
  const [panel, setPanel] = useState<'item' | 'categories' | null>(null)
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<string[]>([])
  const photoPreview = useMemo(() => itemImageFile ? URL.createObjectURL(itemImageFile) : itemImageUrl, [itemImageFile, itemImageUrl])
  useEffect(() => () => { if (photoPreview && itemImageFile) URL.revokeObjectURL(photoPreview) }, [photoPreview, itemImageFile])
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  function resetCategory() {
    setCategoryId(null)
    setCategoryName('')
    setCategoryActive(true)
  }

  function resetItem() {
    setItemId(null)
    setItemCategoryId('')
    setItemName('')
    setItemDescription('')
    setItemImageUrl(null)
    setItemImageFile(null)
    if (imageInputRef.current) imageInputRef.current.value = ''
    setItemPrice('')
    setItemAvailable(true)
    setItemIsDrink(false)
    setDrinkOptions(defaultDrinkOptions())
  }

  function editCategory(category: MenuCategory) {
    setCategoryId(category.id)
    setCategoryName(category.name)
    setCategoryActive(category.is_active)
    setError('')
    setMessage('')
  }

  function editItem(item: MenuItem) {
    setItemId(item.id)
    setItemCategoryId(String(item.menu_category_id))
    setItemName(item.name)
    setItemDescription(item.description ?? '')
    setItemImageUrl(item.image_url)
    setItemImageFile(null)
    if (imageInputRef.current) imageInputRef.current.value = ''
    setItemPrice(item.price)
    setItemAvailable(item.is_available)
    setItemIsDrink(item.is_drink)
    setDrinkOptions(item.drink_options ?? defaultDrinkOptions())
    setError('')
    setMessage('')
  }

  function openAddItem(categoryIdForNew?: number) {
    resetItem()
    if (categoryIdForNew !== undefined) setItemCategoryId(String(categoryIdForNew))
    else if (/^\d+$/.test(filter[0] ?? '')) setItemCategoryId(filter[0])
    setError('')
    setMessage('')
    setPanel('item')
  }

  function openEditItem(item: MenuItem) {
    editItem(item)
    setPanel('item')
  }

  function closePanel() {
    if (busy) return
    setPanel(null)
    resetItem()
    resetCategory()
    setError('')
  }

  async function toggleAvailable(item: MenuItem, available: boolean) {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.saveItem({
        menu_category_id: item.menu_category_id,
        name: item.name,
        description: item.description,
        price: Number(item.price),
        is_available: available,
        is_drink: item.is_drink,
        drink_options: item.drink_options,
      }, item.id)
      await onChanged()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update this item.')
    } finally {
      setBusy(false)
    }
  }

  async function toggleCategoryActive(category: MenuCategory, active: boolean) {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.saveCategory({ name: category.name, is_active: active }, category.id)
      await onChanged()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update this category.')
    } finally {
      setBusy(false)
    }
  }

  async function saveCategory(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.saveCategory({
        name: categoryName.trim(),
        is_active: categoryActive,
      }, categoryId ?? undefined)
      await onChanged()
      resetCategory()
      setMessage('Category saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save category.')
    } finally {
      setBusy(false)
    }
  }

  async function saveItem(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setMessage('')
    let itemSaved = false
    try {
      const saved = await api.saveItem({
        menu_category_id: Number(itemCategoryId),
        name: itemName.trim(),
        description: itemDescription.trim() || null,
        price: Number(itemPrice),
        is_available: itemAvailable,
        is_drink: itemIsDrink,
        drink_options: itemIsDrink ? drinkOptions : null,
      }, itemId ?? undefined)
      itemSaved = true
      setItemId(saved.id)
      if (itemImageFile) {
        const withImage = await api.uploadItemImage(saved.id, itemImageFile)
        setItemImageUrl(withImage.image_url)
        setItemImageFile(null)
        if (imageInputRef.current) imageInputRef.current.value = ''
      }
      await onChanged()
      resetItem()
      setPanel(null)
      setMessage('Menu item saved.')
    } catch (caught) {
      const detail = caught instanceof Error ? caught.message : 'Please try again.'
      setError(itemSaved ? `Menu item saved, but the photo or list could not update. ${detail}` : detail)
    } finally {
      setBusy(false)
    }
  }

  async function removeItemImage() {
    if (itemId === null) return
    setBusy(true)
    setError('')
    try {
      await api.removeItemImage(itemId)
      setItemImageUrl(null)
      await onChanged()
      setMessage('Menu image removed.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not remove menu image.')
    } finally { setBusy(false) }
  }

  async function removeCategory(category: MenuCategory) {
    if (!window.confirm(`Delete ${category.name}? Its items must be removed first.`)) return
    setBusy(true)
    setError('')
    try {
      await api.deleteCategory(category.id)
      await onChanged()
      if (categoryId === category.id) resetCategory()
      setMessage('Category deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete category.')
    } finally {
      setBusy(false)
    }
  }

  async function removeItem(item: MenuItem) {
    if (!window.confirm(`Delete ${item.name}?`)) return
    setBusy(true)
    setError('')
    try {
      await api.deleteItem(item.id)
      await onChanged()
      if (itemId === item.id) resetItem()
      setMessage('Menu item deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete menu item.')
    } finally {
      setBusy(false)
    }
  }

  function toggleSize(size: DrinkSize, selected: boolean) {
    setDrinkOptions((current) => ({
      ...current,
      sizes: selected ? [...current.sizes, size] : current.sizes.filter((entry) => entry !== size),
    }))
  }

  const itemsByCategory = new Map(categories.map((category) => [category.id, [] as MenuItem[]]))
  for (const item of items) itemsByCategory.get(item.menu_category_id)?.push(item)

  const activeFilter = filter[0] ?? ''
  const needle = query.trim().toLowerCase()
  const matches = (item: MenuItem) => !needle || item.name.toLowerCase().includes(needle) || (item.description ?? '').toLowerCase().includes(needle)
  const visibleGroups = categories
    .filter((category) => !activeFilter || String(category.id) === activeFilter)
    .map((category) => ({ category, items: (itemsByCategory.get(category.id) ?? []).filter(matches) }))
    .filter((group) => !needle || group.items.length > 0)
  const shownCount = visibleGroups.reduce((total, group) => total + group.items.length, 0)
  const filtering = Boolean(needle || activeFilter)
  const filterOptions = categories.map((category) => ({ value: String(category.id), label: category.name, count: itemsByCategory.get(category.id)?.length ?? 0 }))
  const failure = error && <AlertBanner variant="danger" title="Something went wrong" className="mb-4">{error}</AlertBanner>

  function clearPickedPhoto() {
    setItemImageFile(null)
    if (imageInputRef.current) imageInputRef.current.value = ''
  }

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="text-[13px] text-fg-muted">What you serve</p>
          <h1 className={pageTitle}>Menu</h1>
          <p className={pageLead}>Group your menu by category. Add each food or drink where staff will find it.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="secondary" leadingIcon={<FolderCog />} onClick={() => { resetCategory(); setError(''); setMessage(''); setPanel('categories') }}>Categories · {categories.length}</Button>
          <Button leadingIcon={<Plus />} disabled={categories.length === 0} onClick={() => openAddItem()}>Add item</Button>
        </div>
      </header>

      {panel === null && failure}
      {panel === null && message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(open) => { if (!open) setMessage('') }} />}

      {categories.length === 0
        ? <EmptyState variant="first-use" title="Start with a category" description="Categories group your menu, for example Coffee, Mains or Desserts. Add one, then add your items." primaryAction={{ label: 'Add a category', onClick: () => setPanel('categories') }} />
        : <>
          <div className="grid gap-3">
            <Input className="max-w-md" type="search" leadingIcon={<Search />} value={query} onValueChange={setQuery} placeholder="Search the menu" aria-label="Search menu items" />
            {categories.length > 1 && <FilterChips aria-label="Filter by category" options={filterOptions} value={filter} onValueChange={setFilter} all="All items" allCount={items.length} clearLabel={false} />}
          </div>

          {filtering && shownCount === 0 && <EmptyState variant="no-results" title="No items match" description="Try a different word, or show every category again." primaryAction={{ label: 'Clear search and filter', onClick: () => { setQuery(''); setFilter([]) } }} />}

          {visibleGroups.map(({ category, items: list }) => (
            <section key={category.id} className={`${card} overflow-hidden`} aria-label={category.name}>
              <div className="flex items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
                <div className="flex min-w-0 items-center gap-2">
                  <h2 className="truncate text-sm font-semibold">{category.name}</h2>
                  <Badge>{list.length}</Badge>
                  {!category.is_active && <Badge tone="warning">Hidden</Badge>}
                </div>
                <Button variant="ghost" size="sm" leadingIcon={<Plus />} onClick={() => openAddItem(category.id)}>Add item</Button>
              </div>
              {list.length === 0
                ? <p className="px-5 py-6 text-sm text-fg-muted">No items in this category yet.</p>
                : <ul className="divide-y divide-border">
                  {list.map((item) => (
                    <li key={item.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3 sm:gap-x-4 sm:gap-y-3 sm:px-5">
                      <div className="flex min-w-[220px] flex-1 items-center gap-3">
                        <div className="grid size-14 flex-none place-items-center overflow-hidden rounded-[14px] bg-subtle text-fg-subtle">
                          {item.image_url
                            ? <img className="size-full object-cover" src={item.image_url} alt="" loading="lazy" />
                            : item.is_drink ? <Coffee size={22} strokeWidth={1.5} aria-hidden="true" /> : <UtensilsCrossed size={22} strokeWidth={1.5} aria-hidden="true" />}
                        </div>
                        <div className="min-w-0">
                          <div className="flex items-center gap-2">
                            <p className={`truncate text-sm font-medium ${item.is_available ? '' : 'text-fg-muted'}`}>{item.name}</p>
                            {item.is_drink && <Badge size="sm" tone="accent">Drink</Badge>}
                          </div>
                          {item.description && <p className="truncate text-[13px] leading-5 text-fg-muted">{item.description}</p>}
                        </div>
                      </div>
                      <p className="text-sm font-medium tabular-nums sm:w-28 sm:text-right">{currency} {Number(item.price).toFixed(2)}</p>
                      <div className="sm:w-[116px]">
                        <Switch size="sm" checked={item.is_available} disabled={busy} onCheckedChange={(available) => void toggleAvailable(item, available)} label={item.is_available ? 'Available' : 'Sold out'} aria-label={`${item.name} available for orders`} />
                      </div>
                      <div className="ml-auto flex gap-1">
                        <IconButton aria-label={`Edit ${item.name}`} variant="ghost" disabled={busy} onClick={() => openEditItem(item)}><Pencil /></IconButton>
                        <IconButton aria-label={`Delete ${item.name}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void removeItem(item)}><Trash2 /></IconButton>
                      </div>
                    </li>
                  ))}
                </ul>}
            </section>
          ))}
        </>}

      <Sheet
        open={panel === 'item'}
        title={itemId ? 'Edit item' : 'Add item'}
        description={itemId ? 'Changes apply to new orders straight away.' : 'It appears on the menu as soon as you save.'}
        onClose={closePanel}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={closePanel}>Cancel</Button>
          <Button type="submit" form="menu-item-form" loading={busy} disabled={categories.length === 0}>{itemId ? 'Save item' : 'Add item'}</Button>
        </>}
      >
        {panel === 'item' && failure}
        <form id="menu-item-form" className="grid gap-5" onSubmit={(event) => void saveItem(event)}>
          <Input label="Item name" value={itemName} onValueChange={setItemName} required maxLength={255} placeholder="e.g. Flat White" />
          <div className="grid gap-5 sm:grid-cols-2">
            <label>
              <span className={fieldLabel}>Category</span>
              <select className={selectClass} value={itemCategoryId} onChange={(event) => setItemCategoryId(event.target.value)} required>
                <option value="">Choose category</option>
                {categories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}
              </select>
            </label>
            <Input label={`Price`} prefix={currency} type="number" inputMode="decimal" min="0" max="99999999.99" step="0.01" value={itemPrice} onValueChange={setItemPrice} required placeholder="0.00" />
          </div>
          <Textarea label="Description" hint="Optional. Shown to customers when they order." value={itemDescription} onValueChange={setItemDescription} maxLength={2000} minRows={2} />

          <div>
            <span className={fieldLabel}>Photo</span>
            <input ref={imageInputRef} type="file" accept="image/png,image/jpeg,image/webp" className="sr-only" tabIndex={-1} aria-label="Menu photo" onChange={(event) => setItemImageFile(event.target.files?.[0] ?? null)} />
            {photoPreview
              ? <div className="flex items-center gap-4">
                <img className="size-20 flex-none rounded-[16px] object-cover shadow-[var(--shadow-hairline)]" src={photoPreview} alt={`Photo for ${itemName || 'this item'}`} />
                <div className="flex flex-wrap gap-2">
                  <Button type="button" variant="secondary" size="sm" disabled={busy} onClick={() => imageInputRef.current?.click()}>Replace</Button>
                  {itemImageFile
                    ? <Button type="button" variant="ghost" size="sm" onClick={clearPickedPhoto}>Undo</Button>
                    : itemId !== null && <Button type="button" variant="ghost" size="sm" disabled={busy} onClick={() => void removeItemImage()}>Remove</Button>}
                </div>
              </div>
              : <button type="button" onClick={() => imageInputRef.current?.click()} className="flex w-full flex-col items-center gap-1 rounded-[16px] border border-dashed border-[var(--track-strong)] px-4 py-6 text-fg-muted outline-none transition-colors hover:bg-subtle focus-visible:ring-2 focus-visible:ring-[var(--select)]">
                <ImagePlus size={22} strokeWidth={1.5} aria-hidden="true" />
                <span className="text-sm font-medium text-fg">Add a photo</span>
                <span className="text-xs">PNG, JPG or WebP · up to 2 MB</span>
              </button>}
          </div>

          <div className="grid gap-4 rounded-[16px] bg-subtle p-4">
            <Switch checked={itemAvailable} onCheckedChange={setItemAvailable} label="Available for orders" description="Turn off when it is sold out." />
            <Switch checked={itemIsDrink} onCheckedChange={setItemIsDrink} label="This is a drink" description="Drinks go to the bar and can offer size, hot or iced, sugar and ice choices." />
          </div>

          {itemIsDrink && <fieldset className="grid gap-4 rounded-[16px] bg-subtle p-4">
            <legend className="sr-only">Choices offered for this drink</legend>
            <div><p className="text-sm font-medium">Choices offered for this drink</p><p className="text-[13px] leading-5 text-fg-muted">Standard size is always available. Turn on only the choices you want staff to offer.</p></div>
            {(['temperature', 'sugar', 'ice'] as const).map((choice) => <Switch key={choice} checked={drinkOptions[choice]} onCheckedChange={(selected) => setDrinkOptions((current) => ({ ...current, [choice]: selected }))} label={choice === 'temperature' ? 'Hot or iced' : choice === 'sugar' ? 'Sugar level' : 'Ice level'} />)}
            <Switch checked={drinkOptions.sizes.includes('small')} onCheckedChange={(selected) => toggleSize('small', selected)} label="Small size" />
            <Switch checked={drinkOptions.sizes.includes('large')} onCheckedChange={(selected) => toggleSize('large', selected)} label="Large size" />
          </fieldset>}
        </form>
      </Sheet>

      <Sheet open={panel === 'categories'} title="Categories" description="Group your menu. Turn a category off to hide it." onClose={closePanel}>
        {panel === 'categories' && failure}
        {panel === 'categories' && message && <AlertBanner key={message} variant="success" title={message} className="mb-4" />}
        <form className="grid gap-4 rounded-[16px] bg-subtle p-4" onSubmit={(event) => void saveCategory(event)}>
          <Input label={categoryId ? 'Rename category' : 'New category'} value={categoryName} onValueChange={setCategoryName} required maxLength={255} placeholder="e.g. Coffee" />
          <Switch checked={categoryActive} onCheckedChange={setCategoryActive} label="Active" description="Inactive categories are hidden." />
          <div className="flex gap-2">
            <Button type="submit" loading={busy}>{categoryId ? 'Save category' : 'Add category'}</Button>
            {categoryId && <Button type="button" variant="ghost" onClick={resetCategory}>Cancel</Button>}
          </div>
        </form>
        <ul className="mt-5 divide-y divide-border">
          {categories.length === 0 && <li className="py-6 text-center text-sm text-fg-muted">Add a category to start your menu.</li>}
          {categories.map((category) => (
            <li key={category.id} className="flex items-center gap-3 py-3">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{category.name}</p>
                <p className="text-[13px] text-fg-muted">{itemsByCategory.get(category.id)?.length ?? 0} items</p>
              </div>
              <Switch size="sm" checked={category.is_active} disabled={busy} onCheckedChange={(active) => void toggleCategoryActive(category, active)} aria-label={`${category.name} active`} />
              <IconButton aria-label={`Rename ${category.name}`} variant="ghost" disabled={busy} onClick={() => editCategory(category)}><Pencil /></IconButton>
              <IconButton aria-label={`Delete ${category.name}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void removeCategory(category)}><Trash2 /></IconButton>
            </li>
          ))}
        </ul>
      </Sheet>
    </div>
  )
}
