"use client"

import { Navbar } from "./navbar"

export function LayoutWrapper({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-vintage-cream text-vintage-ink selection:bg-brand-gold selection:text-vintage-ink">
      <Navbar />
      <main className="pt-16 pb-12 px-4 md:px-8 max-w-7xl mx-auto">{children}</main>
    </div>
  )
}
