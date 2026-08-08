import {
  Anthropic,
  DeepSeek,
  Gemini,
  Grok,
  Moonshot,
  OpenAI,
  Qwen,
} from '@lobehub/icons'
import { Check, Copy } from 'lucide-react'
import { useEffect, useRef, useState, type ComponentType } from 'react'
import { useTranslation } from 'react-i18next'

import { cn } from '@/lib/utils'

interface ApiKeyCardProps {
  className?: string
}

interface BrandLogo {
  name: string
  // Color subcomponent renders the brand-colored mark
  Logo: ComponentType<{ size?: number }>
}

// Brand marks shown in the "works with everything" row.
const LOGOS: BrandLogo[] = [
  { name: 'OpenAI', Logo: OpenAI },
  { name: 'Claude', Logo: Anthropic },
  { name: 'Gemini', Logo: Gemini.Color },
  { name: 'DeepSeek', Logo: DeepSeek.Color },
  { name: 'Qwen', Logo: Qwen.Color },
  { name: 'Kimi', Logo: Moonshot },
  { name: 'Grok', Logo: Grok },
]

const DISPLAY_KEY = 'sk-••••••••••••••••••••••••'

// Balance counts up once when the card scrolls into view.
function useCountUp(target: number, decimals = 2) {
  const [value, setValue] = useState(0)
  const ref = useRef<HTMLSpanElement>(null)
  const started = useRef(false)

  useEffect(() => {
    const el = ref.current
    if (!el) return

    const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
    if (mq.matches) {
      setValue(target)
      return
    }

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting || started.current) return
        started.current = true
        const start = performance.now()
        const duration = 1200
        const tick = (now: number) => {
          const p = Math.min((now - start) / duration, 1)
          const eased = 1 - Math.pow(1 - p, 3)
          setValue(eased * target)
          if (p < 1) requestAnimationFrame(tick)
        }
        requestAnimationFrame(tick)
        observer.disconnect()
      },
      { threshold: 0.5 }
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [target])

  return {
    ref,
    text: value.toLocaleString('en-US', {
      minimumFractionDigits: decimals,
      maximumFractionDigits: decimals,
    }),
  }
}

export function ApiKeyCard(props: ApiKeyCardProps) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState(false)
  const balance = useCountUp(128.5)

  const handleCopy = () => {
    setCopied(true)
    window.setTimeout(() => setCopied(false), 1600)
  }

  return (
    <div className={cn('w-full max-w-md lg:max-w-lg', props.className)}>
      <div
        className={cn(
          'relative overflow-hidden rounded-2xl border p-6 backdrop-blur-sm',
          'border-border/60 bg-white/95 shadow-[0_20px_50px_-25px_rgba(15,23,42,0.18)]',
          'dark:border-white/[0.06] dark:bg-[#0b0f17]/95 dark:shadow-[0_20px_60px_-25px_rgba(0,0,0,0.7)]'
        )}
      >
        {/* Ambient gradient glow */}
        <div
          aria-hidden
          className='pointer-events-none absolute -top-16 -right-16 size-48 rounded-full opacity-40 blur-3xl dark:opacity-30'
          style={{
            background:
              'radial-gradient(circle, oklch(0.72 0.18 250 / 60%) 0%, transparent 70%)',
          }}
        />

        {/* Header: account + status */}
        <div className='relative flex items-center justify-between'>
          <div className='flex items-center gap-2'>
            <span className='relative flex size-2'>
              <span className='absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75' />
              <span className='relative inline-flex size-2 rounded-full bg-emerald-500' />
            </span>
            <span className='text-foreground/50 text-xs font-medium'>
              {t('Account active')}
            </span>
          </div>
          <span className='text-foreground/40 font-mono text-[10px] tracking-wider uppercase'>
            {t('Pay as you go')}
          </span>
        </div>

        {/* Balance */}
        <div className='relative mt-5'>
          <p className='text-muted-foreground/60 text-[11px] tracking-wider uppercase'>
            {t('Balance')}
          </p>
          <div className='mt-1 flex items-baseline gap-1'>
            <span className='text-foreground/70 text-lg font-medium'>$</span>
            <span
              ref={balance.ref}
              className='text-4xl font-bold tracking-tight tabular-nums'
            >
              {balance.text}
            </span>
          </div>
        </div>

        {/* API key */}
        <div className='relative mt-5'>
          <p className='text-muted-foreground/60 mb-1.5 text-[11px] tracking-wider uppercase'>
            {t('Your API key')}
          </p>
          <div className='border-border/50 bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2.5 dark:bg-white/[0.03]'>
            <code className='text-foreground/75 flex-1 truncate font-mono text-xs'>
              {DISPLAY_KEY}
            </code>
            <button
              type='button'
              onClick={handleCopy}
              className='text-muted-foreground/70 hover:text-foreground hover:bg-muted flex size-7 shrink-0 items-center justify-center rounded-md transition-colors'
              aria-label={t('Copy API key')}
            >
              {copied ? (
                <Check className='size-3.5 text-emerald-500' />
              ) : (
                <Copy className='size-3.5' />
              )}
            </button>
          </div>
        </div>

        {/* Works with everything */}
        <div className='border-border/40 relative mt-5 border-t pt-4'>
          <p className='text-muted-foreground/60 mb-3 text-[11px] tracking-wider uppercase'>
            {t('Works with every model')}
          </p>
          <div className='flex items-center gap-2'>
            {LOGOS.map(({ name, Logo }) => (
              <div
                key={name}
                title={name}
                className='border-border/40 bg-background flex size-9 items-center justify-center rounded-lg border transition-transform duration-200 hover:-translate-y-0.5'
              >
                <Logo size={18} />
              </div>
            ))}
            <div className='border-border/40 bg-muted/40 text-muted-foreground flex size-9 items-center justify-center rounded-lg border text-[10px] font-bold dark:bg-white/[0.03]'>
              +96
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
