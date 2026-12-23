import type { InputHTMLAttributes, ReactNode } from 'react'

interface Props extends InputHTMLAttributes<HTMLInputElement> {
  label?: string
  icon?: ReactNode
}

export function TextInput({ label, icon, className = '', id, ...rest }: Props) {
  const inputId = id ?? rest.name
  return (
    <label htmlFor={inputId} className={`flex flex-col gap-1.5 text-sm ${className}`}>
      {label && <span className="text-xs font-medium text-slate-600">{label}</span>}
      <span className="relative flex items-center">
        {icon && <span className="pointer-events-none absolute left-2.5 text-slate-400">{icon}</span>}
        <input
          id={inputId}
          className={`h-9 w-full rounded-lg border border-slate-200 bg-white text-sm text-slate-800 shadow-sm outline-none placeholder:text-slate-400 focus:border-blue-400 focus:ring-4 focus:ring-blue-100 ${icon ? 'pl-8 pr-3' : 'px-3'}`}
          {...rest}
        />
      </span>
    </label>
  )
}
