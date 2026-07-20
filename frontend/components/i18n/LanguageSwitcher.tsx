"use client";
import { Locale, useLocale } from "./LocaleProvider";
export function LanguageSwitcher(){const{locale,setLocale,t}=useLocale();return <label className="text-sm font-semibold text-slate-600"><span className="sr-only">{t("language")}</span><select aria-label={t("language")} className="rounded-lg border border-slate-200 bg-white px-3 py-2" value={locale} onChange={(event)=>setLocale(event.target.value as Locale)}><option value="ar">العربية</option><option value="en">English</option><option value="id">Indonesia</option></select></label>}
