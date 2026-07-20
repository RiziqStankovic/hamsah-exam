"use client";
import { AcademicCapIcon } from "@heroicons/react/24/outline";
import { LanguageSwitcher } from "@/components/i18n/LanguageSwitcher";
import { useLocale } from "@/components/i18n/LocaleProvider";

export function AuthShell({title,subtitle,children}:{title:string;subtitle:string;children:React.ReactNode}){
  const {t}=useLocale();
  return <main className="grid min-h-screen bg-brand-paper lg:grid-cols-[1fr_1.1fr]">
    <section className="hidden bg-brand-navy p-14 text-white lg:flex lg:flex-col lg:justify-between">
      <a className="flex items-center gap-3 text-xl font-black" href="/"><span className="grid h-12 w-12 place-items-center rounded-full bg-brand-sky text-brand-navy"><AcademicCapIcon className="h-7 w-7"/></span>Hamasah Exam</a>
      <div><p className="text-sm font-bold uppercase tracking-[.25em] text-brand-gold">Hamasah International</p><h2 className="mt-5 max-w-xl text-5xl font-black leading-tight">{t("authHero")}</h2></div>
      <p className="text-sm text-white/45">© 2026 Hamasah International</p>
    </section>
    <section className="flex min-h-screen items-center justify-center p-6 sm:p-10"><div className="w-full max-w-md"><div className="mb-8 flex items-center justify-between lg:justify-end"><a className="flex items-center gap-2 font-black text-brand-navy lg:hidden" href="/">Hamasah Exam</a><LanguageSwitcher/></div><div className="rounded-3xl bg-white p-7 shadow-card sm:p-10"><h1 className="text-3xl font-black text-brand-navy">{title}</h1><p className="mt-2 text-slate-500">{subtitle}</p><div className="mt-8">{children}</div></div></div></section>
  </main>
}
