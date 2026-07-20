export function Field({label,...props}:React.InputHTMLAttributes<HTMLInputElement>&{label:string}){return <label className="block text-sm font-bold text-brand-navy">{label}<input {...props} className="mt-2 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-base font-normal outline-none transition focus:border-brand-blue focus:ring-4 focus:ring-brand-sky/20"/></label>}

