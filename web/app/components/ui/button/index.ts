import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Button } from './Button.vue'

export const buttonVariants = cva(
  'inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-md border-2 text-base font-bold transition-colors select-none cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*=size-])]:size-4',
  {
    variants: {
      variant: {
        default: 'border-foreground bg-primary text-primary-foreground hover:bg-[#ffd966]',
        secondary: 'border-foreground bg-background text-foreground hover:bg-secondary',
        outline: 'border-foreground bg-background text-foreground hover:bg-secondary',
        ghost: 'border-transparent bg-transparent text-foreground hover:bg-secondary',
        destructive: 'border-destructive bg-destructive text-destructive-foreground hover:bg-[#8a2f18]',
        'destructive-outline': 'border-destructive bg-background text-destructive hover:bg-[#fdf2ef]',
        link: 'border-transparent bg-transparent text-[#7d4c00] underline underline-offset-3 hover:text-foreground',
      },
      size: {
        default: 'min-h-11 px-4 py-2',
        sm: 'min-h-11 px-3 py-1.5 text-sm',
        lg: 'min-h-12 px-5 py-2.5 text-base',
        icon: 'size-11',
        'icon-sm': 'size-11',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
)
export type ButtonVariants = VariantProps<typeof buttonVariants>
