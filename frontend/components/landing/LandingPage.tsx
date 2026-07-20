import Link from"next/link";
import{AcademicCapIcon,CheckBadgeIcon,ClockIcon,ShieldCheckIcon}from"@heroicons/react/24/outline";
import{publicExams}from"@/lib/public-exams";
import{LandingContent}from"@/components/landing/LandingContent";
import{PublicExamCard}from"@/components/landing/PublicExamCard";
const features=[ClockIcon,CheckBadgeIcon,ShieldCheckIcon];
export async function LandingPage({apiReady}:{apiReady:boolean}){const exams=await publicExams("?limit=3");return <LandingContent apiReady={apiReady}><section id="exams" className="mx-auto max-w-7xl px-6 py-16 lg:px-12"><div className="flex flex-wrap items-end justify-between gap-4"><div><p className="text-xs font-black uppercase tracking-[.22em] text-brand-blue">Ujian terbaru</p><h2 className="mt-2 text-3xl font-black text-brand-navy">Pilih ujian yang tersedia</h2></div><Link className="rounded-xl border border-brand-blue px-4 py-3 text-sm font-bold text-brand-blue" href="/exams">Lihat semua ujian</Link></div><div className="mt-8 grid gap-5 md:grid-cols-3">{exams.items.length?exams.items.map(exam=><PublicExamCard exam={exam} key={exam.id}/>):<p className="rounded-2xl bg-white p-6 text-slate-500 shadow-card">Belum ada ujian published.</p>}</div></section></LandingContent>}
export const landingFeatures=features;
export const Logo=AcademicCapIcon;
