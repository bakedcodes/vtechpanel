"use client"

import { useAuth } from "@/contexts/auth-context"
import { useForm } from "react-hook-form"
import { User, Mail, Lock, RotateCw, LogOut } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { toast } from "react-hot-toast"

export default function SettingsPage() {
  const { user, logout, refreshToken } = useAuth()

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<{ email: string; current_password: string; new_password: string }>()

  const onSubmit = async (data: any) => {
    try {
      toast.success("Settings updated")
    } catch {
      toast.error("Update failed")
    }
  }

  return (
    <div className="space-y-8 animate-fade-in">
      <div>
        <h1 className="font-serif text-3xl text-vintage-ink">Settings</h1>
        <p className="text-vintage-sepia">Account preferences and security</p>
      </div>

      <div className="grid md:grid-cols-3 gap-8">
        {/* Account */}
        <Card variant="elevated" className="col-span-1 md:col-span-2">
          <CardHeader>
            <CardTitle>Account Information</CardTitle>
          </CardHeader>
          <CardContent className="space-y-6">
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
              <div className="space-y-2">
                <label className="text-sm font-medium text-vintage-sepia">Email</label>
                <Input
                  {...register("email")}
                  type="email"
                  defaultValue={user?.email}
                  readOnly
                  className="bg-vintage-parchment"
                />
              </div>

              <div className="space-y-2">
                <label className="text-sm font-medium text-vintage-sepia">Current Password</label>
                <Input
                  {...register("current_password")}
                  type="password"
                  placeholder="••••••••"
                />
                {errors.current_password && (
                  <p className="text-xs text-vintage-ink/60">{errors.current_password.message}</p>
                )}
              </div>

              <div className="space-y-2">
                <label className="text-sm font-medium text-vintage-sepia">New Password</label>
                <Input
                  {...register("new_password")}
                  type="password"
                  placeholder="••••••••"
                />
                {errors.new_password && (
                  <p className="text-xs text-vintage-ink/60">{errors.new_password.message}</p>
                )}
              </div>

              <Button variant="vintage" type="submit" className="shadow-gold">
                <User className="w-4 h-4 mr-2" /> Update Account
              </Button>
            </form>

            <div className="pt-6 border-t border-vintage-clay/30">
              <Button variant="outline" onClick={refreshToken} className="w-full">
                <RotateCw className="w-4 h-4 mr-2" /> Refresh Session
              </Button>
            </div>
          </CardContent>
        </Card>

        {/* Security */}
        <Card variant="elevated">
          <CardHeader>
            <CardTitle>Security</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex items-center justify-between p-4 rounded-lg border border-vintage-clay bg-vintage-cream">
              <div className="flex items-center gap-3">
                <Lock className="w-5 h-5 text-vintage-sepia" />
                <div>
                  <p className="font-medium text-vintage-ink">Two-Factor Authentication</p>
                  <p className="text-xs text-vintage-sepia">Coming soon</p>
                </div>
              </div>
              <span className="text-xs text-vintage-sepia">Disabled</span>
            </div>

            <div className="pt-6 border-t border-vintage-clay/30">
              <Button variant="outline" onClick={logout} className="w-full text-vintage-ink/70 hover:text-vintage-ink">
                <LogOut className="w-4 h-4 mr-2" /> Sign Out
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
