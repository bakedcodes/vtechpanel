"use client"

import { useEffect, useState } from "react"
import { useParams, useRouter } from "next/navigation"
import { useAuth } from "@/contexts/auth-context"
import { 
  Layers, 
  Activity, 
  Shield, 
  Globe, 
  Clock,
  Plus,
  Play,
  Pause,
  Download,
  RefreshCw,
  Trash2,
  Copy
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { getServer, sendCommand, type Server, getServerPhishlets, getServerLures, getServerSessions, type PhishletInfo, type LureInfo, type SessionInfo } from "@/lib/api"
import { toast } from "react-hot-toast"

type Phishlet = { name: string; enabled: boolean; hostname: string }
type Lure = { id: string; name: string; phishlet: string; hostname: string; url: string }
type Session = { id: string; phishlet: string; username: string; password: string; timestamp: string }

export default function ServerPage() {
  const { id } = useParams()
  const serverId = Array.isArray(id) ? id[0] : id
  const router = useRouter()
  const { user } = useAuth()
  const [server, setServer] = useState<Server | null>(null)
  const [phishlets, setPhishlets] = useState<Phishlet[]>([])
  const [lures, setLures] = useState<Lure[]>([])
  const [sessions, setSessions] = useState<Session[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)

  useEffect(() => {
    loadServer()
  }, [serverId])

  async function loadServer() {
    if (!serverId) return
    setLoading(true)
    try {
      const srv = await getServer(serverId)
      setServer(srv)
      // Load data via agent
      await loadPhishlets()
      await loadLures()
      await loadSessions()
    } catch {
      toast.error("Failed to load server data")
    } finally {
      setLoading(false)
    }
  }

  async function loadPhishlets() {
    try {
      const data = await getServerPhishlets(serverId!)
      setPhishlets(data.map((p: PhishletInfo) => ({
        name: p.name,
        enabled: p.status === "enabled",
        hostname: p.hostname,
      })))
    } catch {
      // silent
    }
  }

  async function loadLures() {
    try {
      const data = await getServerLures(serverId!)
      setLures(data.map((l: LureInfo) => ({
        id: l.id,
        name: l.id,
        phishlet: l.phishlet,
        hostname: l.hostname || "",
        url: l.url || "",
      })))
    } catch {
      // silent
    }
  }

  async function loadSessions() {
    try {
      const data = await getServerSessions(serverId!)
      setSessions(data.map((s: SessionInfo) => ({
        id: s.id,
        phishlet: s.phishlet || "",
        username: s.username || "",
        password: s.password || "",
        timestamp: s.created_at || "",
      })))
    } catch {
      // silent
    }
  }

  async function handleAction(type: string, args: string) {
    if (!serverId || !server) return
    setRefreshing(true)
    try {
      await sendCommand(server.server_id, type, args)
      toast.success("Command sent to server")
      await loadServer()
    } catch {
      toast.error("Command failed")
    } finally {
      setRefreshing(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-[50vh]">
        <div className="w-8 h-8 border-3 border-vintage-clay border-t-brand-gold rounded-full animate-spin" />
      </div>
    )
  }

  if (!server) {
    return <div className="text-center py-20">Server not found</div>
  }

  return (
    <div className="space-y-8 animate-fade-in">
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
          <LinkBack />
          <h1 className="font-serif text-3xl text-vintage-ink">{server.domain}</h1>
          <p className="text-vintage-sepia">{server.public_ip} • evilginx2 instance</p>
        </div>
        <div className="flex gap-3">
          <Badge variant={server.status === "active" ? "online" : "offline"}>
            {server.status.charAt(0).toUpperCase() + server.status.slice(1)}
          </Badge>
          <Button variant="outline" size="sm" onClick={() => loadServer()}>
            <RefreshCw className="w-4 h-4 mr-2" /> Refresh
          </Button>
        </div>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">
        {/* Phishlets */}
        <Card variant="elevated" className="lg:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between pb-4">
            <div className="flex items-center gap-2">
              <Layers className="w-5 h-5 text-brand-gold" />
              <CardTitle>Phishlets</CardTitle>
            </div>
            <Button variant="outline" size="sm" onClick={() => handleAction("exec", JSON.stringify({ command: "phishlets", args: ["list"] }))}>
              <Plus className="w-3 h-3 mr-1" /> Add
            </Button>
          </CardHeader>
          <CardContent>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead>
                  <tr className="border-b border-vintage-clay">
                    <th className="pb-3 text-vintage-sepia font-medium">Name</th>
                    <th className="pb-3 text-vintage-sepia font-medium">Hostname</th>
                    <th className="pb-3 text-vintage-sepia font-medium">Status</th>
                    <th className="pb-3 text-vintage-sepia font-medium text-right">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {phishlets.length > 0 ? (
                    phishlets.map((p) => (
                      <tr key={p.name} className="border-b border-vintage-clay/50 hover:bg-vintage-parchment/50 transition-colors">
                        <td className="py-3 font-medium text-vintage-ink">{p.name}</td>
                        <td className="py-3 font-mono text-sm text-vintage-sepia">{p.hostname}</td>
                        <td className="py-3">
                          <Badge variant={p.enabled ? "online" : "offline"}>
                            {p.enabled ? "Enabled" : "Disabled"}
                          </Badge>
                        </td>
                        <td className="py-3 text-right">
                          <Button variant="outline" size="sm" onClick={() => handleAction("exec", JSON.stringify({ command: "phishlets", args: [p.enabled ? "disable" : "enable", p.name] }))}>
                            {p.enabled ? "Disable" : "Enable"}
                          </Button>
                        </td>
                      </tr>
                    ))
                  ) : (
                    <tr>
                      <td colSpan={4} className="py-8 text-center text-vintage-sepia">
                        No phishlets configured. Use the agent to import phishlets.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>

        {/* Lures */}
        <Card variant="elevated" className="lg:col-span-1">
          <CardHeader className="flex flex-row items-center justify-between pb-4">
            <div className="flex items-center gap-2">
              <Activity className="w-5 h-5 text-brand-gold" />
              <CardTitle>Lures</CardTitle>
            </div>
            <Button variant="outline" size="sm" onClick={() => handleAction("exec", JSON.stringify({ command: "lures", args: ["list"] }))}>
              <Plus className="w-3 h-3 mr-1" /> Add
            </Button>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {lures.length > 0 ? (
                lures.map((l) => (
                  <div key={l.id} className="p-3 rounded-lg border border-vintage-clay bg-vintage-parchment">
                    <div className="flex items-center justify-between mb-1">
                      <span className="text-sm font-medium text-vintage-ink">{l.name}</span>
                      <Badge variant="online" className="text-xs">{l.phishlet}</Badge>
                    </div>
                    <div className="flex items-center gap-2">
                      <span className="text-xs text-vintage-sepia font-mono">{l.hostname}</span>
                      <Button variant="ghost" size="sm" onClick={() => navigator.clipboard.writeText(l.url)}>
                        <Copy className="w-3 h-3" />
                      </Button>
                    </div>
                  </div>
                ))
              ) : (
                <div className="text-center py-6 text-vintage-sepia text-sm">
                  No lures configured
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Sessions */}
      <Card variant="elevated">
        <CardHeader className="flex flex-row items-center justify-between pb-4">
          <div className="flex items-center gap-2">
            <Shield className="w-5 h-5 text-brand-gold" />
            <CardTitle>Captured Sessions</CardTitle>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={() => handleAction("exec", JSON.stringify({ command: "sessions", args: ["list"] }))}>
              <RefreshCw className="w-3 h-3 mr-1" /> Refresh
            </Button>
            <Button variant="outline" size="sm">
              <Download className="w-3 h-3 mr-1" /> Export
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-vintage-clay">
                  <th className="pb-3 text-vintage-sepia font-medium">ID</th>
                  <th className="pb-3 text-vintage-sepia font-medium">Phishlet</th>
                  <th className="pb-3 text-vintage-sepia font-medium">Credentials</th>
                  <th className="pb-3 text-vintage-sepia font-medium">Time</th>
                  <th className="pb-3 text-vintage-sepia font-medium text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {sessions.length > 0 ? (
                  sessions.map((s) => (
                    <tr key={s.id} className="border-b border-vintage-clay/50">
                      <td className="py-3 font-mono text-xs text-vintage-sepia">{s.id}</td>
                      <td className="py-3 font-medium text-vintage-ink">{s.phishlet}</td>
                      <td className="py-3">
                        <div className="flex items-center gap-2">
                          <span className="text-xs text-vintage-sepia">{s.username}</span>
                          <span className="text-xs font-mono text-vintage-sepia">••••••</span>
                        </div>
                      </td>
                      <td className="py-3 text-xs text-vintage-sepia">{s.timestamp}</td>
                      <td className="py-3 text-right">
                        <Button variant="ghost" size="sm" onClick={() => navigator.clipboard.writeText(s.username)}>
                          <Copy className="w-3 h-3" />
                        </Button>
                      </td>
                    </tr>
                  ))
                ) : (
                  <tr>
                    <td colSpan={5} className="py-8 text-center text-vintage-sepia">
                      No captured sessions yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

function LinkBack() {
  const router = useRouter()
  return (
    <Button variant="ghost" size="sm" onClick={() => router.back()}>
      <ArrowLeft className="w-3 h-3 mr-1" /> Back
    </Button>
  )
}

function ArrowLeft({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="M19 12H5M12 19l-7-7 7-7" />
    </svg>
  )
}
