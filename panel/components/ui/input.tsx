"use client"

import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { clsx } from "clsx"
import { twMerge } from "tailwind-merge"

import { forwardRef } from "react"

const inputVariants = cva(
  "flex w-full min-w-0 rounded-md border border-vintage-clay bg-vintage-cream text-vintage-ink shadow-sm placeholder:text-vintage-sepia/50 focus:border-brand-gold focus:ring-1 focus:ring-brand-gold disabled:cursor-not-allowed disabled:opacity-50",
  {
    variants: {
      size: {
        sm: "h-9 px-3 text-sm",
        default: "h-10 px-4 text-sm",
        lg: "h-11 px-6 text-base",
        vintage: "h-12 px-6 text-base font-serif border-brand-gold/30",
      },
    },
    defaultVariants: {
      size: "default",
    },
  }
)

export interface InputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'size'>,
    VariantProps<typeof inputVariants> {}

const Input = forwardRef<HTMLInputElement, InputProps>(({ className, type, size, ...props }, ref) => {
  return (
    <input
      type={type}
      ref={ref}
      className={twMerge(inputVariants({ size, className }))}
      {...props}
    />
  )
})

Input.displayName = "Input"

export { Input, inputVariants }
