"use client";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

interface HealthStatus {
  status: string;
  service: string;
}

export default function DashboardPage() {
  const router = useRouter();
  const [health, setHealth] = useState<HealthStatus | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("pension_token");
    if (!token) {
      router.push("/auth/signin");
      return;
    }
    fetch("/api/pension/health")
      .then((r) => r.json())
      .then(setHealth)
      .catch(() => setHealth({ status: "unreachable", service: "pension" }));
  }, [router]);

  const navItems = [
    { label: "Contributors", href: "/contributors", icon: "👥" },
    { label: "Contributions", href: "/contributions", icon: "💰" },
    { label: "Benefits", href: "/benefits", icon: "📋" },
    { label: "Investment Portfolio", href: "/portfolio", icon: "📈" },
    { label: "Compliance", href: "/compliance", icon: "✅" },
    { label: "PENCOM Reports", href: "/reports", icon: "📑" },
    { label: "Valuation", href: "/valuation", icon: "📊" },
    { label: "Accounting", href: "/accounting", icon: "🏦" },
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-blue-900 text-white px-6 py-4 flex items-center justify-between shadow">
        <h1 className="text-xl font-bold">TNI Pension Portal</h1>
        <div className="flex items-center gap-4">
          {health && (
            <span className={`text-xs px-2 py-1 rounded-full font-medium ${health.status === "ok" ? "bg-green-500" : "bg-red-500"}`}>
              API {health.status}
            </span>
          )}
          <button
            onClick={() => { localStorage.removeItem("pension_token"); router.push("/auth/signin"); }}
            className="text-sm text-blue-200 hover:text-white"
          >
            Sign out
          </button>
        </div>
      </header>

      <main className="p-6">
        <h2 className="text-2xl font-semibold text-gray-800 mb-6">Dashboard</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {navItems.map((item) => (
            <a
              key={item.href}
              href={item.href}
              className="bg-white rounded-xl shadow-sm border border-gray-100 p-5 flex flex-col items-center gap-2 hover:shadow-md hover:border-blue-200 transition-all"
            >
              <span className="text-3xl">{item.icon}</span>
              <span className="text-sm font-medium text-gray-700">{item.label}</span>
            </a>
          ))}
        </div>
      </main>
    </div>
  );
}
