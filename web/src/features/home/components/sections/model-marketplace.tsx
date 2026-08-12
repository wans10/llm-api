import {Claude, DeepSeek, Doubao, Gemini, OpenAI, Qwen} from '@lobehub/icons'
import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import type { ComponentType, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

interface CuratedModel {
  id: string
  name: string
  provider: string
  icon: ReactNode
  /** Short capability tag, translated via t() at render time */
  tagKey: string
}

const brand = (Icon: ComponentType<{ size?: number }>): ReactNode => (
  <Icon size={26} />
)

// Curated flagship models — static showcase, not fetched from the backend.
const CURATED_MODELS: CuratedModel[] = [
  {
    id: 'claude-fable-5',
    name: 'Claude Fable 5',
    provider: 'Anthropic',
    icon: brand(Claude.Color),
    tagKey: 'Long context & coding',
  },
  {
    id: 'gpt-5-6-sol',
    name: 'GPT-5.6 Sol',
    provider: 'OpenAI',
    icon: brand(OpenAI),
    tagKey: 'Flagship multimodal',
  },
  {
    id: 'gemini-3-1-pro',
    name: 'Gemini 3.1 Pro',
    provider: 'Google',
    icon: brand(Gemini.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'qwen3.8-max',
    name: 'Qwen3.8 Max',
    provider: 'Alibaba Cloud',
    icon: brand(Qwen.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'doubao-seed-2.1-pro',
    name: 'Doubao-Seed-2.1 Pro',
    provider: 'Volcengine',
    icon: brand(Doubao.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'deepseek-v4-pro',
    name: 'DeepSeek V4 Pro',
    provider: 'DeepSeek',
    icon: brand(DeepSeek.Color),
    tagKey: 'Massive context window',
  },
]

export function ModelMarketplace() {
  const { t } = useTranslation()

  return (
    <section className='border-border/40 relative z-10 border-t px-6 py-24 md:py-32'>
      <div className='mx-auto max-w-6xl'>
        <AnimateInView className='mb-12 md:mb-16'>
          <p className='text-muted-foreground mb-3 text-xs font-medium tracking-widest uppercase'>
            {t('Model Marketplace')}
          </p>
          <h2 className='text-2xl leading-tight font-bold tracking-tight md:text-3xl'>
            {t('All the models you love,')}
            <br />
            {t('behind one API')}
          </h2>
          <p className='text-muted-foreground/80 mt-4 max-w-2xl text-sm leading-relaxed'>
            {t(
              'Switch between providers without changing your code — one key works with them all.'
            )}
          </p>
        </AnimateInView>

        <div className='grid gap-4 md:grid-cols-3'>
          {CURATED_MODELS.map((m, i) => (
            <AnimateInView
              key={m.id}
              delay={i * 100}
              animation='fade-up'
              className='group border-border/50 bg-card hover:border-border hover:bg-muted/20 relative flex flex-col rounded-xl border p-6 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-[0_8px_30px_-12px_rgba(15,23,42,0.15)]'
            >
              <div className='flex items-center gap-3'>
                <div className='border-border/40 bg-background flex size-12 shrink-0 items-center justify-center rounded-xl border'>
                  {m.icon}
                </div>
                <div className='min-w-0'>
                  <h3 className='truncate text-base font-semibold'>{m.name}</h3>
                  <p className='text-muted-foreground truncate text-xs'>
                    {m.provider}
                  </p>
                </div>
              </div>

              <p className='text-muted-foreground/80 mt-5 text-sm leading-relaxed'>
                {t(m.tagKey)}
              </p>

              <div className='mt-auto pt-5'>
                <span className='text-muted-foreground/50 group-hover:text-foreground/70 inline-flex items-center gap-1 text-xs font-medium transition-colors'>
                  {t('Available now')}
                  <ArrowRight className='size-3 transition-transform duration-200 group-hover:translate-x-0.5' />
                </span>
              </div>
            </AnimateInView>
          ))}
        </div>

        <AnimateInView delay={120} className='mt-10 flex justify-center'>
          <Button
            variant='outline'
            className='border-border/50 hover:border-border hover:bg-muted/50 group rounded-lg'
            render={<Link to='/pricing' />}
          >
            {t('Browse all models')}
            <ArrowRight className='ml-1 size-3.5 transition-transform duration-200 group-hover:translate-x-0.5' />
          </Button>
        </AnimateInView>
      </div>
    </section>
  )
}
