import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Tabs } from './Tabs.vue'
export { default as TabsContent } from './TabsContent.vue'
export { default as TabsList } from './TabsList.vue'
export { default as TabsTrigger } from './TabsTrigger.vue'

export const tabsListVariants = cva(
  'inline-flex flex-wrap items-center rounded-md border-2 border-foreground bg-background p-0.5 text-foreground',
  {
    variants: {
      variant: {
        default: 'bg-background',
        line: 'border-0 gap-1 bg-transparent p-0',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  },
)

export type TabsListVariants = VariantProps<typeof tabsListVariants>
