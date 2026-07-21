import{EyeIcon,EyeSlashIcon}from"@heroicons/react/24/outline";
import{useState}from"react";

export function Field({label,type,...props}:React.InputHTMLAttributes<HTMLInputElement>&{label:string}){const[show,setShow]=useState(false);const isPassword=type==="password";return <label className="block text-sm font-bold text-brand-navy">{label}<span className="relative mt-2 block"><input {...props} type={isPassword&&show?"text":type} className={`w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-base font-normal outline-none transition focus:border-brand-blue focus:ring-4 focus:ring-brand-sky/20 ${isPassword?"pe-12":""}`}/>{isPassword&&<button type="button" className="absolute inset-y-0 end-0 grid w-12 place-items-center text-slate-500 hover:text-brand-blue" onClick={()=>setShow(v=>!v)} aria-label={show?"Sembunyikan password":"Tampilkan password"}>{show?<EyeSlashIcon className="h-5 w-5"/>:<EyeIcon className="h-5 w-5"/>}</button>}</span></label>}

