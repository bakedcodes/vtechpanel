"use client"

import Link from "next/link"
import { useAuth } from "@/contexts/auth-context"
import { usePathname } from "next/navigation"
import { 
  Home, 
  Shield, 
  Layers, 
  Activity, 
  CreditCard, 
  Settings, 
  LogOut,
  Menu,
  X
} from "lucide-react"
import { useState } from "react"

const navItems = [
  { href: "/dashboard", label: "Dashboard", icon: Home },
  { href: "/billing", label: "Billing", icon: CreditCard },
  { href: "/settings", label: "Settings", icon: Settings },
]

export function Navbar() {
  const { user, token, logout } = useAuth()
  const pathname = usePathname()
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)

  if (!token) return null

  return (
    <nav className="fixed top-0 left-0 z-50 w-full bg-vintage-ink/95 backdrop-blur-md border-b border-vintage-clay">
      <div className="flex items-center justify-between h-16 px-4 md:px-8">
        <Link href="/dashboard" className="flex items-center gap-2">
          <div className="w-8 h-8 rounded bg-brand-gold flex items-center justify-center">
            <span className="text-vintage-ink font-serif font-bold text-sm">VT</span>
          </div>
          <span className="font-serif font-bold text-xl tracking-tight text-vintage-cream">virtualtech</span>
        </Link>

        <div className="hidden md:flex items-center gap-6">
          {navItems.map((item) => {
            const Icon = item.icon
            const isActive = pathname === item.href
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-2 px-3 py-2 rounded-lg transition-colors ${
                  isActive
                    ? "bg-brand-gold text-vintage-ink"
                    : "text-vintage-cream/80 hover:text-vintage-cream hover:bg-vintage-clay/30"
                }`}
              >
                <Icon size={18} />
                <span className="font-medium text-sm">{item.label}</span>
              </Link>
            )
          })}
        </div>

        <div className="flex items-center gap-3">
          <button onClick={logout} className="text-sm font-medium text-vintage-cream hover:text-brand-gold transition-colors flex items-center gap-2">
            <LogOut size={16} /> Sign out
          </button>
          <button className="md:hidden" onClick={() => setMobileMenuOpen(true)}>
            <Menu size={24} className="text-vintage-cream" />
          </button>
        </div>
      </div>

      {mobileMenuOpen && (
        <div className="md:hidden bg-vintage-ink border-b border-vintage-clay">
          <div className="p-4 space-y-2">
            {navItems.map((item) => {
              const Icon = item.icon
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMobileMenuOpen(false)}
                  className="flex items-center gap-3 px-4 py-3 rounded-lg text-vintage-cream/80 hover:bg-vintage-clay/30 hover:text-vintage-cream transition-colors"
                >
                  <Icon size={20} />
                  <span>{item.label}</span>
                </Link>
              )
            })}
            <button onClick={logout} className="flex items-center gap-3 px-4 py-3 rounded-lg text-vintage-cream/80 hover:bg-vintage-clay/30 transition-colors">
              <LogOut size={20} /> Sign out
            </button>
          </div>
        </div>
      )}
    </nav>
  )
}
