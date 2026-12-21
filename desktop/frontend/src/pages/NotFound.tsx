import { AlertCircle, ArrowLeft, Home } from 'lucide-react'
import { Link } from 'react-router-dom'

export function NotFound() {
  return (
    <div className="min-h-[60vh] flex flex-col items-center justify-center text-center">
      <div className="w-16 h-16 bg-[#EF4444]/10 rounded-full flex items-center justify-center mb-6">
        <AlertCircle className="w-8 h-8 text-[#EF4444]" />
      </div>
      <h1 className="text-3xl font-bold text-white mb-2">Page Not Found</h1>
      <p className="text-[#A1A1AA] mb-8">The page you're looking for doesn't exist.</p>
      <div className="flex items-center gap-2">
        <Link to="/overview" className="btn-primary flex items-center gap-2">
          <Home className="w-4 h-4" />
          Back to Dashboard
        </Link>
      </div>
    </div>
  )
}
