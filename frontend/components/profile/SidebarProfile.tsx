"use client";
import{useState}from"react";
import{UserCircleIcon}from"@heroicons/react/24/outline";
import{useRouter}from"next/navigation";
import{authRequest,Session}from"@/lib/auth-api";

type User=Session["user"]&{avatar_url?:string;profile_image_url?:string;photo_url?:string;picture?:string};
type Props={user:User;collapsed?:boolean;label?:string};

export function SidebarProfile({user,collapsed=false,label}:Props){
  const router=useRouter();
  const[resetting,setResetting]=useState(false);
  const[message,setMessage]=useState("");
  const name=user.full_name?.trim()||user.email;
  const initials=name.split(/\s+/).filter(Boolean).slice(0,2).map(part=>part[0]?.toUpperCase()).join("")||user.email[0]?.toUpperCase()||"U";
  const roleLabel=label||user.role.replace("_"," ");
  const photo=user.avatar_url||user.profile_image_url||user.photo_url||user.picture;
  async function resetPassword(){
    setResetting(true);setMessage("");
    try{
      const response=await authRequest<{dev_otp?:string}>("forgot-password",{email:user.email});
      const query=new URLSearchParams({email:user.email});
      if(response.dev_otp)query.set("dev_otp",response.dev_otp);
      router.push(`/reset-password?${query}`);
    }catch(value){setMessage(value instanceof Error?value.message:"Gagal mengirim reset password")}finally{setResetting(false)}
  }
  if(collapsed)return <div className="border-b border-slate-100 p-3"><div className="grid h-12 w-12 place-items-center overflow-hidden rounded-2xl bg-gradient-to-br from-brand-blue to-brand-navy text-sm font-black text-white shadow-card" title={`${name} - ${user.email}`}>{photo?<img className="h-full w-full object-cover" src={photo} alt={name}/>:initials}</div></div>;
  return <section className="border-b border-slate-100 p-4">
    <div className="rounded-2xl bg-slate-50 p-4">
      <div className="flex items-center gap-3">
        <div className="grid h-14 w-14 shrink-0 place-items-center overflow-hidden rounded-2xl bg-gradient-to-br from-brand-blue to-brand-navy text-base font-black text-white shadow-card" aria-hidden="true">{photo?<img className="h-full w-full object-cover" src={photo} alt={name}/>:initials||<UserCircleIcon className="h-8 w-8"/>}</div>
        <div className="min-w-0">
          <p className="truncate text-sm font-black text-brand-navy" title={name}>{name}</p>
          <p className="mt-0.5 truncate text-xs font-bold text-slate-500" title={user.email}>{user.email}</p>
        </div>
      </div>
      <p className="mt-3 rounded-full bg-white px-3 py-1 text-center text-[11px] font-black uppercase tracking-wide text-brand-blue shadow-sm">{roleLabel}</p>
      <button className="mt-3 w-full rounded-xl border border-brand-blue/20 bg-white px-3 py-2 text-xs font-black text-brand-blue transition hover:border-brand-blue hover:bg-brand-sky/20 disabled:opacity-60" disabled={resetting} onClick={resetPassword} type="button">{resetting?"Mengirim...":"Reset password"}</button>
      {message&&<p className="mt-2 rounded-lg bg-red-50 px-3 py-2 text-xs font-bold text-red-600">{message}</p>}
      <div className="mt-3 space-y-1.5 rounded-xl bg-white p-3 text-xs text-slate-600 shadow-sm">
        <ProfileRow label="WhatsApp/Telepon" value={user.phone_number}/>
        <ProfileRow label="Jenis kelamin" value={genderLabel(user.gender)}/>
        <ProfileRow label="Tanggal lahir" value={formatDate(user.birth_date)}/>
        <ProfileRow label="Alamat" value={user.address}/>
      </div>
    </div>
  </section>
}
function ProfileRow({label,value}:{label:string;value?:string}){return <p className="flex gap-2"><span className="shrink-0 font-bold text-slate-400">{label}:</span><span className="min-w-0 break-words text-brand-navy">{value||"-"}</span></p>}
function genderLabel(value?:string){return value==="male"?"Laki-laki":value==="female"?"Perempuan":value}
function formatDate(value?:string){if(!value)return"";const date=new Date(value);return Number.isNaN(date.getTime())?value:date.toLocaleDateString("id-ID")}
