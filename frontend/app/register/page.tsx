"use client";
import{FormEvent,useState}from"react";
import{useRouter}from"next/navigation";
import{AuthShell}from"@/components/auth/AuthShell";
import{Field}from"@/components/auth/Field";
import{authRequest}from"@/lib/auth-api";
import{useLocale}from"@/components/i18n/LocaleProvider";

export default function RegisterPage(){
  const router=useRouter();
  const{locale,t}=useLocale();
  const[form,setForm]=useState({full_name:"",email:"",phone_number:"",gender:"",birth_date:"",address:"",password:""});
  const[error,setError]=useState("");
  const[loading,setLoading]=useState(false);
  function formatPhone(value:string){
    const digits=value.replace(/\D/g,"").slice(0,13);
    if(digits.length<=4)return digits;
    if(digits.length<=8)return `${digits.slice(0,4)} ${digits.slice(4)}`;
    return `${digits.slice(0,4)} ${digits.slice(4,8)} ${digits.slice(8)}`;
  }
  async function submit(event:FormEvent){
    event.preventDefault();
    setLoading(true);
    setError("");
    try{
      const result=await authRequest<{dev_otp?:string}>("register",{...form,phone_number:form.phone_number.replace(/\s/g,""),locale});
      const query=new URLSearchParams({email:form.email});
      if(result.dev_otp)query.set("dev_otp",result.dev_otp);
      router.push(`/verify-email?${query}&sent=1`);
    }catch(value){
      setError(value instanceof Error?value.message:"Error");
    }finally{
      setLoading(false);
    }
  }
  return <AuthShell title={t("participantAccount")} subtitle={t("registerSubtitle")}><form className="space-y-5" onSubmit={submit}><Field label={t("fullName")} autoComplete="name" required minLength={2} value={form.full_name} onChange={e=>setForm({...form,full_name:e.target.value})}/><Field label={t("email")} type="email" autoComplete="email" required value={form.email} onChange={e=>setForm({...form,email:e.target.value})}/><Field label="Nomor WhatsApp / Telepon" type="tel" autoComplete="tel" inputMode="numeric" placeholder="Contoh: 0812 3456 7890" required value={form.phone_number} onChange={e=>setForm({...form,phone_number:formatPhone(e.target.value)})}/><label className="block text-sm font-bold text-brand-navy">Jenis kelamin<select className="mt-2 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 font-normal outline-none transition focus:border-brand-blue focus:ring-2 focus:ring-brand-blue/20" required value={form.gender} onChange={e=>setForm({...form,gender:e.target.value})}><option value="">Pilih jenis kelamin</option><option value="male">Laki-laki</option><option value="female">Perempuan</option></select></label><Field label="Tanggal lahir" type="date" required value={form.birth_date} onChange={e=>setForm({...form,birth_date:e.target.value})}/><label className="block text-sm font-bold text-brand-navy">Alamat<textarea className="mt-2 min-h-24 w-full rounded-xl border border-slate-200 px-4 py-3 font-normal outline-none transition focus:border-brand-blue focus:ring-2 focus:ring-brand-blue/20" required minLength={5} value={form.address} onChange={e=>setForm({...form,address:e.target.value})}/></label><Field label={t("password")} type="password" autoComplete="new-password" required minLength={8} maxLength={72} value={form.password} onChange={e=>setForm({...form,password:e.target.value})}/>{error&&<p className="rounded-xl bg-red-50 p-3 text-sm text-red-700">{error}</p>}<button className="w-full rounded-xl bg-brand-blue px-5 py-3 font-bold text-white disabled:opacity-60" disabled={loading}>{loading?t("registering"):t("register")}</button></form><p className="mt-6 text-center text-sm text-slate-500">{t("alreadyAccount")} <a className="font-bold text-brand-blue" href="/login">{t("signIn")}</a></p></AuthShell>;
}
