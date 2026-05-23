import Link from "next/link";

export default function Home() {
  return (
    <main className="min-h-screen flex flex-col items-center justify-center bg-gradient-to-br from-blue-900 to-blue-700 text-white">
      <div className="text-center space-y-6 px-4">
        <h1 className="text-4xl font-bold tracking-tight">TNI Pension Portal</h1>
        <p className="text-blue-200 text-lg max-w-md">
          PENCOM-compliant pension fund administration for Nigerian PFAs and employers.
        </p>
        <div className="flex gap-4 justify-center mt-8">
          <Link
            href="/dashboard"
            className="px-6 py-3 bg-white text-blue-900 font-semibold rounded-lg hover:bg-blue-50 transition-colors"
          >
            Open Dashboard
          </Link>
          <Link
            href="/auth/signin"
            className="px-6 py-3 border border-white text-white font-semibold rounded-lg hover:bg-blue-800 transition-colors"
          >
            Sign In
          </Link>
        </div>
      </div>
    </main>
  );
}
