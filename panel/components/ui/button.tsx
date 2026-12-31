"use client"

import * as React from "react"
import { Slot } from "@radix-ui/react-slot"
import { cva, type VariantProps } from "class-variance-authority"
import { clsx } from "clsx"
import { twMerge } from "tailwind-merge"

import { forwardRef } from "react"

const buttonVariants = cva(
  "inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-vintage-sepia disabled:pointer-events-none disabled:opacity-50",
  {
    variants: {
      variant: {
        default: "bg-vintage-ink text-vintage-cream hover:bg-vintage-sepia hover:text-vintage-cream",
        gold: "bg-brand-gold text-vintage-ink hover:bg-brand-gold-dark hover:text-vintage-ink shadow-vintage",
        ghost: "hover:bg-vintage-parchment hover:text-vintage-ink",
        outline: "border border-vintage-clay bg-vintage-cream text-vintage-ink hover:bg-vintage-parchment",
        vintage: "bg-vintage-ink border border-brand-gold text-brand-gold hover:bg-brand-gold hover:text-vintage-ink transition-all",
      },
      size: {
        default: "h-10 px-4 py-2",
        sm: "h-9 rounded-md px-3",
        lg: "h-11 rounded-xl px-8",
        vintage: "h-11 rounded-lg px-8 py-3 font-serif text-lg",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean
}

const Button = forwardRef<HTMLButtonElement, ButtonProps>(({ className, variant, size, asChild = false, ...props }, ref) => {
  const Comp = asChild ? Slot : "button"
  return (
    <Comp
      ref={ref}
      className={twMerge(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
})

Button.displayName = "Button"

export { buttonVariants, Button }
