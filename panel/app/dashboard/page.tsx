"use client"

import { useEffect, useState } from "react"
import { useAuth } from "@/contexts/auth-context"
import { useRouter } from "next/navigation"
import { 
  Layers, 
  Activity, 
  Shield, 
  Globe, 
  Clock,
  AlertCircle,
  CheckCircle
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { listServers, getSubscription, type Server } from "@/lib/api"
import { toast } from "react-hot-toast"

export default function DashboardPage() {
  const { user } = useAuth()
  const router = useRouter()
  const [servers, setServers] = useState<Server[]>([])
  const [subscription, setSubscription] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadData()
  }, [])

  async function loadData() {
    try {
      const [srvs, sub] = await Promise.all([listServers(), getSubscription()])
      setServers(srvs)
      setSubscription(sub)
    } catch {
      // handled by api interceptor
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

  const hasServer = servers.length > 0
  const server = servers[0]

  return (
    <div className="space-y-8 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <h1 className="font-serif text-3xl text-vintage-ink">Dashboard</h1>
          <p className="text-vintage-sepia">Manage your phishing simulation infrastructure</p>
        </div>
        <div className="flex gap-3">
          {!hasServer && (
            <Button variant="vintage" size="lg" onClick={() => router.push("/billing")}>
              Activate Server
            </Button>
          )}
          {hasServer && (
            <Button asChild variant="gold" size="lg">
              <a href={`/server/${server.server_id}`}>Manage Server</a>
            </Button>
          )}
        </div>
      </div>

      {/* Subscription Status */}
      <Card variant="gold" className="overflow-hidden">
        <CardHeader className="flex flex-row items-center justify-between pb-4">
          <div>
            <CardTitle className="text-lg">Subscription</CardTitle>
            <p className="text-sm text-vintage-sepia">{user?.email}</p>
          </div>
          <div className="flex items-center gap-2">
            <Badge variant={subscription?.status === "active" ? "online" : "offline"}>
              {subscription?.status?.charAt(0).toUpperCase() + subscription?.status?.slice(1)}
            </Badge>
          </div>
        </CardHeader>
        <CardContent className="grid md:grid-cols-3 gap-6 pt-0">
          <div className="border-r border-vintage-clay/30 pr-6">
            <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Plan</p>
            <p className="font-serif font-semibold text-vintage-ink">
              {subscription?.plan || "N/A"} • {subscription?.status === "active" ? "Active" : "Inactive"}
            </p>
          </div>
          <div className="border-r border-vintage-clay/30 pr-6">
            <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Expires</p>
            <p className="font-serif font-semibold text-vintage-ink">
              {subscription?.expires_at ? new Date(subscription.expires_at).toLocaleDateString() : "N/A"}
            </p>
          </div>
          <div>
            <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-1">Server</p>
            <p className="font-serif font-semibold text-vintage-ink">
              {hasServer ? server.domain : "Not assigned"}
            </p>
          </div>
        </CardContent>
      </Card>

      {!hasServer ? (
        <Card variant="elevated" className="text-center py-16">
          <Shield className="w-16 h-16 mx-auto text-vintage-sepia/30 mb-6" />
          <CardTitle>No server assigned yet</CardTitle>
          <p className="text-vintage-sepia max-w-md mx-auto">
            Complete your subscription payment to get your dedicated evilginx2 instance provisioned.
          </p>
          <Button asChild variant="vintage" className="mt-6 shadow-gold">
            <a href="/billing">Activate Subscription</a>
          </Button>
        </Card>
      ) : (
        <div className="grid md:grid-cols-3 gap-6">
          {/* Status Card */}
          <Card variant="elevated">
            <CardHeader>
              <CardTitle>Server Status</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between">
                <span className="text-sm text-vintage-sepia">Status</span>
                <Badge variant={server.status === "active" ? "online" : "offline"}>
                  {server.status.charAt(0).toUpperCase() + server.status.slice(1)}
                </Badge>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm text-vintage-sepia">Domain</span>
                <span className="font-mono text-sm">{server.domain}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm text-vintage-sepia">IP Address</span>
                <span className="font-mono text-sm">{server.public_ip}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm text-vintage-sepia">Last Heartbeat</span>
                <span className="text-sm font-mono">
                  {server.last_heartbeat ? new Date(server.last_heartbeat).toLocaleTimeString() : "—"}
                </span>
              </div>
            </CardContent>
          </Card>

          {/* Quick Actions */}
          <Card variant="elevated">
            <CardHeader>
              <CardTitle>Quick Actions</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <Button variant="outline" className="w-full justify-start" onClick={() => router.push(`/server/${server.server_id}`)}>
                <Layers className="w-4 h-4 mr-2" /> Manage Phishlets & Lures
              </Button>
              <Button variant="outline" className="w-full justify-start" onClick={() => router.push(`/server/${server.server_id}`)}>
                <Activity className="w-4 h-4 mr-2" /> View Captured Sessions
              </Button>
              <Button variant="outline" className="w-full justify-start">
                <Globe className="w-4 h-4 mr-2" /> DNS Configuration
              </Button>
            </CardContent>
          </Card>

          {/* Info */}
          <Card variant="elevated">
            <CardHeader>
              <CardTitle>About Your Instance</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <p className="text-sm text-vintage-sepia">
                Your dedicated evilginx2 instance runs 24/7 on an isolated VPS. 
                All traffic is proxied through your configured domain with automatic TLS certificates.
              </p>
              <div className="pt-4 border-t border-vintage-clay/30">
                <p className="text-xs text-vintage-sepia uppercase tracking-widest mb-2">Support</p>
                <p className="text-sm font-medium text-vintage-ink">Need help? Contact your account administrator.</p>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}
