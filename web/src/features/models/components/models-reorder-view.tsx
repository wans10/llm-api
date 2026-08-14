import {
  DndContext,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core'
import {
  SortableContext,
  arrayMove,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { GripVertical } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import { reorderModel } from '../api'
import { modelsQueryKeys } from '../lib/query-keys'
import type { Model, Vendor } from '../types'

const SORT_ORDER_GAP = 1024

/**
 * Compute a sort_order value that sits strictly between the given neighbors,
 * so a single reordered row never collides with values assigned to other
 * pages. Falls back to a fixed gap at either end of the list.
 *
 * `0` means "unset" (sorts last, see model/pricing.go) — it must not be
 * treated as a real ordering value when computing a midpoint, or the newly
 * dragged row would be squeezed before an unrelated unset-order model.
 */
function computeMidpointSortOrder(
  prevOrder: number | undefined,
  nextOrder: number | undefined
): number {
  const prev = prevOrder && prevOrder > 0 ? prevOrder : undefined
  const next = nextOrder && nextOrder > 0 ? nextOrder : undefined

  if (prev === undefined && next === undefined) {
    return SORT_ORDER_GAP
  }
  if (prev === undefined) {
    return Math.max(1, Math.floor((next as number) / 2))
  }
  if (next === undefined) {
    return prev + SORT_ORDER_GAP
  }
  const mid = Math.floor((prev + next) / 2)
  return mid > prev ? mid : prev + 1
}

function SortableModelRow({
  model,
  vendorMap,
}: {
  model: Model
  vendorMap: Record<number, Vendor>
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: model.id })

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  const iconKey =
    model.icon ||
    vendorMap[model.vendor_id || 0]?.icon ||
    model.model_name?.[0] ||
    'N'
  const { t } = useTranslation()

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={cn(
        'bg-card flex items-center gap-3 rounded-lg border px-3 py-2.5',
        isDragging && 'opacity-50 shadow-lg'
      )}
    >
      <button
        type='button'
        className='text-muted-foreground hover:text-foreground cursor-grab touch-none active:cursor-grabbing'
        {...attributes}
        {...listeners}
        aria-label={t('Drag to reorder')}
      >
        <GripVertical className='size-4' />
      </button>
      <div className='flex size-5 shrink-0 items-center justify-center overflow-hidden'>
        {getLobeIcon(`${iconKey.split('.')[0]}.Avatar.type={'platform'}`, 20)}
      </div>
      <span className='min-w-0 truncate font-mono text-sm'>
        {model.model_name}
      </span>
    </div>
  )
}

export function ModelsReorderView({
  models,
  vendors,
  totalCount,
  onExit,
}: {
  models: Model[]
  vendors: Vendor[]
  totalCount: number
  onExit: () => void
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  // Sort by sort_order on init so the reorder view reflects the same order
  // the pricing page shows (0 = unset, goes last; positive values ascending).
  const [items, setItems] = useState(() =>
    [...models].sort((a, b) => {
      const sa = a.sort_order ?? 0
      const sb = b.sort_order ?? 0
      if (sa === 0 && sb === 0) return 0
      if (sa === 0) return 1
      if (sb === 0) return -1
      if (sa !== sb) return sa - sb
      return (a.model_name ?? '').localeCompare(b.model_name ?? '')
    })
  )

  const vendorMap = useMemo(() => {
    const map: Record<number, Vendor> = {}
    vendors.forEach((v) => {
      map[v.id] = v
    })
    return map
  }, [vendors])

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 4 } })
  )

  const mutation = useMutation({
    mutationFn: ({ id, sortOrder }: { id: number; sortOrder: number }) =>
      reorderModel(id, sortOrder),
    onMutate: () => ({ previousItems: items }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: modelsQueryKeys.lists() })
    },
    onError: (_err, _vars, context) => {
      if (context) {
        setItems(context.previousItems)
      }
      toast.error(t('Failed to save order'))
    },
  })

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    if (!over || active.id === over.id) return

    const oldIndex = items.findIndex((m) => m.id === active.id)
    const newIndex = items.findIndex((m) => m.id === over.id)
    if (oldIndex === -1 || newIndex === -1) return

    const reordered = arrayMove(items, oldIndex, newIndex)
    const movedId = active.id as number
    const movedIndex = reordered.findIndex((m) => m.id === movedId)
    const prevOrder = reordered[movedIndex - 1]?.sort_order
    const nextOrder = reordered[movedIndex + 1]?.sort_order
    const sortOrder = computeMidpointSortOrder(prevOrder, nextOrder)

    // Keep the moved row's sort_order in sync locally so a follow-up drag
    // computes its midpoint against the value just assigned, not the stale
    // pre-drag one.
    reordered[movedIndex] = { ...reordered[movedIndex], sort_order: sortOrder }
    setItems(reordered)

    mutation.mutate({ id: movedId, sortOrder })
  }

  return (
    <div className='flex h-full min-h-0 flex-col gap-3'>
      <div className='bg-muted/50 text-muted-foreground rounded-lg border px-3 py-2 text-xs'>
        {t(
          'Drag to reorder. Sort order applies only within the current page.'
        )}
        {totalCount > models.length && (
          <span className='ml-1'>
            {t('Showing {{shown}} of {{total}} models.', {
              shown: models.length,
              total: totalCount,
            })}
          </span>
        )}
      </div>

      <div className='min-h-0 flex-1 overflow-y-auto'>
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={handleDragEnd}
        >
          <SortableContext
            items={items.map((m) => m.id)}
            strategy={verticalListSortingStrategy}
          >
            <div className='flex flex-col gap-2'>
              {items.map((model) => (
                <SortableModelRow
                  key={model.id}
                  model={model}
                  vendorMap={vendorMap}
                />
              ))}
            </div>
          </SortableContext>
        </DndContext>
      </div>

      <div className='flex justify-end'>
        <Button size='sm' onClick={onExit}>
          {t('Done')}
        </Button>
      </div>
    </div>
  )
}
