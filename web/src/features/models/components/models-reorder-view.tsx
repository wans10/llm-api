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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { GripVertical, Loader2 } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import { getAllModelsForReorder, reorderModels } from '../api'
import { modelsQueryKeys } from '../lib/query-keys'
import type { Model, Vendor } from '../types'

/**
 * Sort a model list the same way the pricing page does: `0` means "unset"
 * and sorts last; positive values sort ascending; ties break by name.
 * See model/pricing.go for the authoritative ordering this mirrors.
 */
function sortByRank(models: Model[]): Model[] {
  return [...models].sort((a, b) => {
    const sa = a.sort_order ?? 0
    const sb = b.sort_order ?? 0
    if (sa === 0 && sb === 0) {
      return (a.model_name ?? '').localeCompare(b.model_name ?? '')
    }
    if (sa === 0) return 1
    if (sb === 0) return -1
    if (sa !== sb) return sa - sb
    return (a.model_name ?? '').localeCompare(b.model_name ?? '')
  })
}

function SortableModelRow({
  model,
  rank,
  vendorMap,
}: {
  model: Model
  rank: number
  vendorMap: Record<number, Vendor>
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: model.id })
  const { t } = useTranslation()

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  const iconKey =
    model.icon ||
    vendorMap[model.vendor_id || 0]?.icon ||
    model.model_name?.[0] ||
    'N'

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
      <span className='text-muted-foreground w-8 shrink-0 text-right font-mono text-xs tabular-nums'>
        {rank}
      </span>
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
  vendors,
  onExit,
}: {
  vendors: Vendor[]
  onExit: () => void
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [items, setItems] = useState<Model[]>([])

  const { data, isLoading } = useQuery({
    queryKey: modelsQueryKeys.reorderList(),
    queryFn: getAllModelsForReorder,
    staleTime: 0,
  })

  useEffect(() => {
    if (data?.data) {
      setItems(sortByRank(data.data))
    }
  }, [data])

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
    mutationFn: reorderModels,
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
    const renumbered = reordered.map((m, index) => ({
      ...m,
      sort_order: index + 1,
    }))
    setItems(renumbered)

    mutation.mutate(
      renumbered.map((m) => ({ id: m.id, sort_order: m.sort_order as number }))
    )
  }

  if (isLoading) {
    return (
      <div className='flex h-full min-h-0 flex-1 items-center justify-center'>
        <Loader2 className='text-muted-foreground size-6 animate-spin' />
      </div>
    )
  }

  return (
    <div className='flex h-full min-h-0 flex-col gap-3'>
      <div className='bg-muted/50 text-muted-foreground rounded-lg border px-3 py-2 text-xs'>
        {t("Drag to reorder. The number on the left is the model's rank.")}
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
              {items.map((model, index) => (
                <SortableModelRow
                  key={model.id}
                  model={model}
                  rank={index + 1}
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
