import { Link } from '@tanstack/react-router'
import { ArrowRight, Coins, Repeat, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

export function Pricing() {
  const { t } = useTranslation()

  const points = [
    {
      icon: <Coins className='size-5' strokeWidth={1.5} />,
      title: t('Only pay for what you use'),
      desc: t('Token-based billing with no hidden fees'),
    },
    {
      icon: <Repeat className='size-5' strokeWidth={1.5} />,
      title: t('No subscription, no minimums'),
      desc: t('Top up any amount and it never expires'),
    },
    {
      icon: <ShieldCheck className='size-5' strokeWidth={1.5} />,
      title: t('Same price across protocols'),
      desc: t('OpenAI, Claude and Gemini formats cost the same'),
    },
  ]

  return (
    <section className='border-border/40 relative z-10 border-t px-6 py-24 md:py-32'>
      <div className='mx-auto max-w-6xl'>
        <AnimateInView className='mb-12 md:mb-16'>
          <p className='text-muted-foreground mb-3 text-xs font-medium tracking-widest uppercase'>
            {t('Pricing')}
          </p>
          <h2 className='text-2xl leading-tight font-bold tracking-tight md:text-3xl'>
            {t('Transparent, pay-as-you-go pricing')}
          </h2>
        </AnimateInView>

        <div className='grid gap-4 md:grid-cols-3'>
          {points.map((p, i) => (
            <AnimateInView
              key={p.title}
              delay={i * 100}
              animation='fade-up'
              className='border-border/50 bg-card hover:border-border hover:bg-muted/20 flex flex-col rounded-xl border p-6 transition-colors duration-300'
            >
              <div className='text-muted-foreground border-border/50 bg-muted/30 mb-4 flex size-11 items-center justify-center rounded-xl border'>
                {p.icon}
              </div>
              <h3 className='mb-1.5 text-base font-semibold'>{p.title}</h3>
              <p className='text-muted-foreground text-sm leading-relaxed'>
                {p.desc}
              </p>
            </AnimateInView>
          ))}
        </div>

        <AnimateInView delay={120} className='mt-10 flex justify-center'>
          <Button
            variant='outline'
            className='border-border/50 hover:border-border hover:bg-muted/50 group rounded-lg'
            render={<Link to='/pricing' />}
          >
            {t('See full pricing')}
            <ArrowRight className='ml-1 size-3.5 transition-transform duration-200 group-hover:translate-x-0.5' />
          </Button>
        </AnimateInView>
      </div>
    </section>
  )
}
