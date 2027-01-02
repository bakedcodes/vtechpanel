"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import { useForm } from "react-hook-form"
import { Loader2, Mail, Lock, ShieldCheck, ArrowRight } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { toast } from "react-hot-toast"

export default function SignupPage() {
  const [isLoading, setIsLoading] = useState(false)
  const router = useRouter()

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<{ email: string; password: string }>()

  const onSubmit = async (data: { email: string; password: string }) => {
    setIsLoading(true)
    try {
      const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"}/api/auth/register`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify(data),
      })

      if (!res.ok) {
        const err = await res.json()
        toast.error(err.error || "Registration failed")
        return
      }

      const json = await res.json()
      localStorage.setItem("vt_access_token", json.access_token)
      localStorage.setItem("vt_refresh_token", json.refresh_token)

      router.push("/dashboard")
      toast.success("Account created. Complete your payment to activate.")
    } catch {
      toast.error("Something went wrong")
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center px-4">
      <Card variant="elevated" className="w-full max-w-md p-8 md:p-12">
        <CardHeader className="text-center mb-8">
          <div className="inline-flex items-center justify-center gap-2 w-12 h-12 rounded bg-brand-gold text-vintage-ink font-serif font-bold mx-auto mb-4">
            VT
          </div>
          <CardTitle className="text-2xl">Create account</CardTitle>
          <CardDescription>Start your 1-month subscription</CardDescription>
        </CardHeader>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
          <div className="space-y-2">
            <label className="text-sm font-medium text-vintage-sepia">Email address</label>
            <Input
              {...register("email")}
              type="email"
              placeholder="you@domain.com"
              className={errors.email ? "border-vintage-ink" : ""}
            />
            {errors.email && (
              <p className="text-xs text-vintage-ink/60">{errors.email.message}</p>
            )}
          </div>

          <div className="space-y-2">
            <label className="text-sm font-medium text-vintage-sepia">Password</label>
            <Input
              {...register("password")}
              type="password"
              placeholder="••••••••"
              className={errors.password ? "border-vintage-ink" : ""}
            />
            {errors.password && (
              <p className="text-xs text-vintage-ink/60">{errors.password.message}</p>
            )}
          </div>

          <div className="bg-vintage-parchment rounded-xl border border-vintage-clay p-5 mb-2">
            <div className="flex items-start gap-3">
              <ShieldCheck className="w-5 h-5 text-brand-gold mt-0.5 shrink-0" />
              <div>
                <p className="text-sm font-medium text-vintage-ink">1-Month Subscription</p>
                <p className="text-xs text-vintage-sepia">
                  Payment required via BTCPay Server (BTC/USDT). Server assigned after payment confirms.
                </p>
              </div>
            </div>
          </div>

          <Button
            type="submit"
            variant="vintage"
            size="lg"
            className="w-full shadow-gold"
            disabled={isLoading}
          >
            {isLoading ? (
              <Loader2 className="w-5 h-5 mr-2 animate-spin" />
            ) : (
              <ShieldCheck size={20} className="mr-2" />
            )}
            Create Account
          </Button>

          <CardFooter className="pt-6 border-t border-vintage-clay">
            <p className="text-sm text-vintage-sepia text-center">
              Already have an account?{" "}
              <Link
                href="/login"
                className="text-brand-gold-dark font-medium hover:underline"
              >
                Sign in
              </Link>
            </p>
          </CardFooter>
        </form>
      </Card>
    </div>
  )
}
