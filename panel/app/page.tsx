"use client"

import { useEffect, useState } from "react"
import Link from "next/link"
import { 
  Shield, 
  Layers, 
  Activity, 
  Zap, 
  Lock,
  Rocket,
  Globe,
  CheckCircle
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"

const features = [
  {
    icon: Shield,
    title: "Dedicated Infrastructure",
    description: "Each customer gets their own isolated evilginx2 instance on a dedicated VPS — no shared resources, no cross-tenant leakage.",
  },
  {
    icon: Layers,
    title: "Phishlet Management",
    description: "Create, enable, and manage phishlets from an intuitive dashboard. No CLI required.",
  },
  {
    icon: Activity,
    title: "Session Capture",
    description: "View captured credentials, tokens, and session cookies in real time. Export data with one click.",
  },
  {
    icon: Zap,
    title: "One-Click Lures",
    description: "Generate and deploy lures instantly. Track clicks and conversions per campaign.",
  },
  {
    icon: Lock,
    title: "TLS Certificates",
    description: "Automatic certificate management via evilginx2 autocert. HTTPS is handled for you.",
  },
  {
    icon: Rocket,
    title: "Crypto Payments",
    description: "Subscribe with BTC/USDT via BTCPay Server. Instant activation upon payment confirmation.",
  },
]

export default function LandingPage() {
  const [scrolled, setScrolled] = useState(false)

  useEffect(() => {
    const handleScroll = () => setScrolled(window.scrollY > 20)
    window.addEventListener("scroll", handleScroll)
    return () => window.removeEventListener("scroll", handleScroll)
  }, [])

  return (
    <div className="relative overflow-hidden">
      {/* Hero Section */}
      <section className="relative pt-20 pb-24 md:pt-32 md:pb-32 px-4">
        <div className="max-w-7xl mx-auto text-center">
          <div className="inline-flex items-center gap-2 px-4 py-1.5 rounded-full border border-brand-gold/30 bg-brand-gold/10 text-brand-gold-dark text-sm font-medium mb-8">
            <span className="relative -top-[1px] flex h-2 w-2 rounded-full bg-brand-gold animate-pulse" />
            BETA LAUNCH — 1 MONTH SUBSCRIPTION
          </div>
          
          <h1 className="font-serif text-5xl md:text-7xl lg:text-8xl font-bold text-vintage-ink leading-tight mb-6 text-balance">
            virtualtech<br />
            <span className="text-brand-gold">Phishing Simulation Platform</span>
          </h1>
          
          <p className="text-lg md:text-xl text-vintage-sepia max-w-2xl mx-auto mb-10 leading-relaxed">
            Premium phishing simulation infrastructure for security professionals. 
            Dedicated evilginx2 instances, automated certificate management, and real-time session capture — 
            all from a beautiful, classy dashboard.
          </p>
          
          <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-16">
            <Button asChild variant="vintage" size="lg" className="w-full sm:w-auto">
              <Link href="/signup">
                Get Started — <span className="font-sans text-sm">1 Month • $49.99</span>
              </Link>
            </Button>
            <Button variant="ghost" size="lg" className="w-full sm:w-auto">
              View Demo
            </Button>
          </div>
        </div>
      </section>

      {/* Trust Bar */}
      <section className="border-y border-vintage-clay bg-vintage-parchment py-8">
        <div className="max-w-7xl mx-auto px-4">
          <p className="text-center text-vintage-sepia text-sm font-medium uppercase tracking-widest">
            Powered by evilginx2 • Crypto-native • Zero shared infrastructure
          </p>
        </div>
      </section>

      {/* Features */}
      <section className="py-24 px-4">
        <div className="max-w-7xl mx-auto">
          <div className="text-center mb-16">
            <h2 className="font-serif text-3xl md:text-4xl text-vintage-ink mb-4">Everything you need</h2>
            <div className="w-24 h-1 bg-brand-gold mx-auto" />
          </div>
          
          <div className="grid md:grid-cols-3 gap-8">
            {features.map((feat) => {
              const Icon = feat.icon
              return (
                <Card key={feat.title} variant="elevated" className="group hover:border-brand-gold/50 transition-all">
                  <CardHeader className="pb-4">
                    <div className="w-12 h-12 rounded-lg bg-vintage-parchment flex items-center justify-center text-brand-gold group-hover:scale-110 transition-transform mb-4">
                      <Icon size={24} />
                    </div>
                    <CardTitle>{feat.title}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <p className="text-vintage-sepia text-sm leading-relaxed">{feat.description}</p>
                  </CardContent>
                </Card>
              )
            })}
          </div>
        </div>
      </section>

      {/* How it works */}
      <section className="py-24 px-4 bg-vintage-parchment">
        <div className="max-w-7xl mx-auto">
          <div className="text-center mb-16">
            <h2 className="font-serif text-3xl md:text-4xl text-vintage-ink mb-4">Simple, secure, isolated</h2>
            <div className="w-24 h-1 bg-brand-gold mx-auto" />
          </div>
          
          <div className="grid lg:grid-cols-3 gap-12 items-start">
            <div className="relative">
              <div className="w-16 h-16 rounded-full bg-vintage-cream border border-vintage-clay flex items-center justify-center text-brand-gold font-serif text-xl mb-6">1</div>
              <h3 className="font-serif text-xl text-vintage-ink mb-3">Subscribe</h3>
              <p className="text-vintage-sepia text-sm leading-relaxed">
                Purchase a 1-month subscription with crypto via BTCPay Server.
              </p>
            </div>
            
            <div className="relative">
              <div className="w-16 h-16 rounded-full bg-vintage-cream border border-vintage-clay flex items-center justify-center text-brand-gold font-serif text-xl mb-6">2</div>
              <h3 className="font-serif text-xl text-vintage-ink mb-3">Deployed</h3>
              <p className="text-vintage-sepia text-sm leading-relaxed">
                Your dedicated evilginx2 instance is provisioned with your domain.
              </p>
            </div>
            
            <div className="relative">
              <div className="w-16 h-16 rounded-full bg-vintage-cream border border-vintage-clay flex items-center justify-center text-brand-gold font-serif text-xl mb-6">3</div>
              <h3 className="font-serif text-xl text-vintage-ink mb-3">Operate</h3>
              <p className="text-vintage-sepia text-sm leading-relaxed">
                Manage phishlets, lures, and sessions from your dashboard.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="py-24 px-4">
        <div className="max-w-3xl mx-auto text-center">
          <div className="relative rounded-3xl bg-vintage-ink border border-brand-gold overflow-hidden shadow-vintage">
            <div className="absolute inset-0 bg-[url('https://images.unsplash.com/photo-1550745165-9bc0b252726f?ixlib=rb-4.0.3&auto=format&fit=crop&w=1200&q=80')] opacity-40" />
            <div className="relative z-10 p-8 md:p-16">
              <h2 className="font-serif text-3xl md:text-4xl text-vintage-cream mb-6">Ready to launch?</h2>
              <p className="text-vintage-cream/80 text-lg mb-10 max-w-lg mx-auto leading-relaxed">
                Get your dedicated evilginx2 instance in minutes. Crypto payment, instant setup.
              </p>
              <Link href="/signup">
                <Button variant="gold" size="lg" className="w-full sm:w-auto shadow-gold">
                  Start Your Subscription
                </Button>
              </Link>
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}
