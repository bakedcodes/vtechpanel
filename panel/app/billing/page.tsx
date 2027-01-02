"use client"

import { useEffect, useState } from "react"
import { useAuth } from "@/contexts/auth-context"
import { useRouter } from "next/navigation"
import { CreditCard, ShieldCheck, Clock, Link as LinkIcon, Banknote, CheckCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { getSubscription, type Subscription } from "@/lib/api"
import { toast } from "react-hot-toast"

export default function BillingPage() {
  const { user } = useAuth()
  const router = useRouter()
  const [subscription, setSubscription] = useState<Subscription | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadData()
  }, [])

  async function loadData() {
    try {
      const sub = await getSubscription()
      setSubscription(sub)
    } catch {
      // handled by interceptor
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-[50vh]">
        <div className="w-8 h-8 border-3 border-vintage-clay border-t-brand-gold rounded-full animate-spin" />
      </div>
    )
  }

  const isActive = subscription?.status === "active"
  const isPending = subscription?.status === "pending_payment"

  return (
    <div className="space-y-8 animate-fade-in">
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="font-serif text-3xl text-vintage-ink">Billing</h1>
          <p className="text-vintage-sepia">Manage your subscription and payment</p>
        </div>
      </div>

      <div className="grid md:grid-cols-3 gap-6">
        {/* Subscription Card */}
        <Card variant="gold" className="col-span-1 md:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between pb-4">
            <div>
              <CardTitle>Subscription Plan</CardTitle>
              <p className="text-sm text-vintage-sepia">{user?.email}</p>
            </div>
            <Badge variant={isActive ? "online" : isPending ? "warning" : "offline"}>
              {subscription?.status ? (subscription.status.charAt(0).toUpperCase() + subscription.status.slice(1)) : '—'}
            </Badge>
          </CardHeader>
          <CardContent className="grid md:grid-cols-3 gap-6 pt-0">
            <div className="border-r border-vintage-clay/30 pr-6">
              <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Plan</p>
              <p className="font-serif font-semibold text-vintage-ink text-lg">
                Monthly — $49.99
              </p>
            </div>
            <div className="border-r border-vintage-clay/30 pr-6">
              <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Status</p>
              <p className="font-serif font-semibold text-vintage-ink text-lg">
                {isActive ? "Active" : isPending ? "Payment Pending" : "Inactive"}
              </p>
            </div>
            <div>
              <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Expires</p>
              <p className="font-serif font-semibold text-vintage-ink text-lg">
                {subscription?.expires_at ? new Date(subscription.expires_at).toLocaleDateString() : "—"}
              </p>
            </div>
          </CardContent>
        </Card>

        {/* Payment Card */}
        <Card variant="elevated">
          <CardHeader>
            <CardTitle>Payment</CardTitle>
          </CardHeader>
          <CardContent className="space-y-5">
            {isPending && (
              <div className="space-y-4">
                <div className="flex items-start gap-3">
                  <ShieldCheck className="w-5 h-5 text-brand-gold mt-0.5 shrink-0" />
                  <div>
                    <p className="font-medium text-vintage-ink">Complete your crypto payment</p>
                    <p className="text-sm text-vintage-sepia">
                      Pay $49.99 via BTCPay Server (BTC/USDT) to activate your server.
                    </p>
                  </div>
                </div>
                <Button variant="vintage" size="lg" className="w-full shadow-gold" onClick={() => router.push("/dashboard")}>
                  <Banknote className="w-4 h-4 mr-2" /> Pay with Crypto
                </Button>
                <p className="text-xs text-vintage-sepia text-center">
                  Your server will be automatically assigned once payment is confirmed.
                </p>
              </div>
            )}
            {isActive && (
              <div className="space-y-4">
                <div className="flex items-start gap-3">
                  <CheckCircle className="w-5 h-5 text-brand-gold mt-0.5 shrink-0" />
                  <div>
                    <p className="font-medium text-vintage-ink">Subscription Active</p>
                    <p className="text-sm text-vintage-sepia">
                      Your payment is confirmed and your server is ready to use.
                    </p>
                  </div>
                </div>
                <Button variant="outline" size="lg" className="w-full" onClick={() => router.push("/dashboard")}>
                  <Clock className="w-4 h-4 mr-2" /> Renew Subscription
                </Button>
              </div>
            )}
            {!subscription && (
              <div className="text-center py-8">
                <Button variant="vintage" size="lg" className="w-full shadow-gold" onClick={() => router.push("/dashboard")}>
                  <ShieldCheck className="w-4 h-4 mr-2" /> Get Started
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <div className="bg-vintage-parchment rounded-xl border border-vintage-clay p-6">
        <div className="flex items-center gap-3">
          <LinkIcon className="w-5 h-5 text-vintage-sepia" />
          <p className="text-sm text-vintage-sepia">
            Payments processed via <strong className="text-vintage-ink">BTCPay Server</strong>. 
            Supported currencies: BTC, USDT (ERC20/TRC20).
          </p>
        </div>
      </div>
    </div>
  )
}
