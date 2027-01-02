"use client"

import * as React from "react"
import { forwardRef } from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { clsx } from "clsx"
import { twMerge } from "tailwind-merge"

const badgeVariants = cva(
  "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2",
  {
    variants: {
      variant: {
        default: "border-vintage-clay bg-vintage-cream text-vintage-ink",
        secondary: "border-vintage-sand bg-vintage-parchment text-vintage-ink",
        destructive: "border-vintage-ink/10 bg-vintage-ink/10 text-vintage-ink",
        outline: "text-vintage-ink border-vintage-clay",
        success: "border-brand-gold/20 bg-brand-gold/10 text-brand-gold-dark",
        warning: "border-vintage-clay/20 bg-vintage-clay/10 text-vintage-clay",
        online: "border-brand-gold/20 bg-brand-gold/10 text-brand-gold-dark",
        offline: "border-vintage-sepia/20 bg-vintage-sepia/10 text-vintage-sepia",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

export interface BadgeProps
  extends React.HTMLAttributes<HTMLDivElement>,
    VariantProps<typeof badgeVariants> {}

const Badge = forwardRef<HTMLDivElement, BadgeProps>(({ className, variant, ...props }, ref) => {
  return (
    <div ref={ref} className={twMerge(badgeVariants({ variant, className }))} {...props} />
  )
})
Badge.displayName = "Badge"

export { Badge, badgeVariants }
