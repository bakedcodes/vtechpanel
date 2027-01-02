import axios, { AxiosError } from "axios"

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"

export const api = axios.create({
  baseURL: API_BASE,
  headers: {
    "Content-Type": "application/json",
  },
})

api.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    const token = localStorage.getItem("vt_access_token")
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      if (typeof window !== "undefined") {
        localStorage.removeItem("vt_access_token")
        localStorage.removeItem("vt_refresh_token")
        window.location.href = "/login"
      }
    }
    return Promise.reject(error)
  }
)

export type Server = {
  server_id: string
  public_ip: string
  domain: string
  status: string
  customer_id?: string
  assigned_at?: string
  last_heartbeat?: string
  agent_version?: string
  created_at: string
}

export type Subscription = {
  subscription_id: string
  status: string
  plan: string
  expires_at: string | null
}

export type MeResponse = {
  customer_id: string
  email: string
  subscription_status: string
}

export type CommandResult = {
  command_id: string
  status: string
  result?: any
}

export async function getMe(): Promise<MeResponse> {
  const res = await api.get<MeResponse>("/api/auth/me")
  return res.data
}

export async function listServers(): Promise<Server[]> {
  const res = await api.get<Server[]>("/api/servers")
  return res.data
}

export async function getServer(id: string): Promise<Server> {
  const res = await api.get<Server>(`/api/servers/${id}`)
  return res.data
}

export async function sendCommand(
  serverId: string,
  type: string,
  args: string
): Promise<CommandResult> {
  const res = await api.post<CommandResult>(
    `/api/servers/${serverId}/command`,
    { type, args }
  )
  return res.data
}

// ===== Agent Data Endpoints (real-time from evilginx2) =====

export type PhishletInfo = {
  name: string
  hostname: string
  status: string
  hidden?: boolean
}

export type LureInfo = {
  id: string
  phishlet: string
  path: string
  hostname?: string
  url?: string
}

export type SessionInfo = {
  id: string
  username?: string
  password?: string
  phishlet?: string
  login_url?: string
  auth_status?: string
  remote_ip?: string
  created_at?: string
}

export async function getServerPhishlets(serverId: string): Promise<PhishletInfo[]> {
  const res = await api.get<PhishletInfo[]>(`/api/servers/${serverId}/phishlets`)
  return res.data || []
}

export async function getServerLures(serverId: string): Promise<LureInfo[]> {
  const res = await api.get<LureInfo[]>(`/api/servers/${serverId}/lures`)
  return res.data || []
}

export async function getServerSessions(serverId: string): Promise<SessionInfo[]> {
  const res = await api.get<SessionInfo[]>(`/api/servers/${serverId}/sessions`)
  return res.data || []
}

export async function getSubscription(): Promise<Subscription> {
  const res = await api.get<Subscription>("/api/billing/subscription")
  return res.data
}
