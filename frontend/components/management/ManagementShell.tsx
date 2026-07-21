"use client";
import{useEffect,useState}from"react";
import Link from"next/link";
import{usePathname,useRouter}from"next/navigation";
import{AcademicCapIcon,ArrowRightStartOnRectangleIcon,ChartBarIcon,ChevronLeftIcon,ChevronRightIcon,ClipboardDocumentCheckIcon,Cog6ToothIcon,DocumentChartBarIcon,HomeIcon,RectangleStackIcon,UserGroupIcon,UsersIcon}from"@heroicons/react/24/outline";
import{LanguageSwitcher}from"@/components/i18n/LanguageSwitcher";
import{SidebarProfile}from"@/components/profile/SidebarProfile";
import{useLocale}from"@/components/i18n/LocaleProvider";
import{authRequest,clearSession,getSession,Session}from"@/lib/auth-api";

type Props={children:(session:Session)=>React.ReactNode};

type NavItem={href:string;label:string;icon:React.ComponentType<{className?:string}>;enabled:boolean;visible:boolean};

export function ManagementShell({children}:Props){
  const{t}=useLocale();const router=useRouter();const pathname=usePathname();const[session,setSession]=useState<Session|null>(null);const[collapsed,setCollapsed]=useState(false);
  useEffect(()=>{const current=getSession();if(!current){router.replace("/login");return}if(current.user.role==="participant"){router.replace("/dashboard");return}setSession(current)},[router]);
  async function logout(){const current=getSession();if(current){try{await authRequest("logout",{refresh_token:current.refresh_token})}catch{}}clearSession();router.replace("/login")}
  if(!session)return <main className="grid min-h-screen place-items-center bg-brand-paper text-slate-500">{t("loadingAccount")}</main>;
  const teacher=session.user.role==="teacher";
  const items:NavItem[]=[
    {href:"/admin",label:t("dashboard"),icon:HomeIcon,enabled:true,visible:true},
    {href:"/admin/questions",label:t("questionBank"),icon:RectangleStackIcon,enabled:true,visible:true},
    {href:"/admin/exams",label:t("manageExams"),icon:ClipboardDocumentCheckIcon,enabled:true,visible:true},
    {href:"/admin/teachers",label:t("teachers"),icon:UserGroupIcon,enabled:!teacher,visible:!teacher},
    {href:"/admin/participants",label:t("participants"),icon:UsersIcon,enabled:true,visible:true},
    {href:"/admin/monitoring",label:t("monitoring"),icon:ChartBarIcon,enabled:true,visible:true},
    {href:"/admin/reports",label:"Report Ujian",icon:DocumentChartBarIcon,enabled:true,visible:true},
    {href:"/admin/settings",label:t("settings"),icon:Cog6ToothIcon,enabled:!teacher,visible:true}
  ].filter(item=>item.visible);
  return <main className="min-h-screen bg-brand-paper text-brand-navy">
    <aside className={`fixed inset-y-0 hidden border-e border-slate-200 bg-white transition-all duration-200 lg:block ${collapsed?"w-20":"w-72"}`}>
      <div className={`flex h-16 items-center border-b border-slate-200 px-4 ${collapsed?"justify-center":"justify-between gap-3"}`}>
        <Link className={`flex min-w-0 items-center gap-3 font-black ${collapsed?"justify-center":""}`} href="/" title="Hamasah Exam">
          <span className="grid h-10 w-10 shrink-0 place-items-center rounded-lg bg-brand-sky"><AcademicCapIcon className="h-6 w-6"/></span>
          {!collapsed&&<span className="truncate">Hamasah Exam</span>}
        </Link>
        {!collapsed&&<button aria-label="Collapse sidebar" className="grid h-9 w-9 shrink-0 place-items-center rounded-lg text-slate-500 hover:bg-slate-100" onClick={()=>setCollapsed(true)} type="button"><ChevronLeftIcon className="h-5 w-5 rtl:rotate-180"/></button>}
      </div>
      <SidebarProfile collapsed={collapsed} user={session.user}/>
      <nav className="space-y-1 p-3">
        {collapsed&&<button aria-label="Extend sidebar" className="mb-2 grid h-10 w-full place-items-center rounded-lg text-slate-500 hover:bg-slate-100" onClick={()=>setCollapsed(false)} type="button"><ChevronRightIcon className="h-5 w-5 rtl:rotate-180"/></button>}
        {items.map(item=><NavEntry collapsed={collapsed} item={item} key={item.href} pathname={pathname} soon={t("comingSoon")}/>) }
      </nav>
    </aside>
    <div className={`transition-all duration-200 ${collapsed?"lg:ps-20":"lg:ps-72"}`}>
      <header className="sticky top-0 z-20 border-b border-slate-200 bg-white/95 px-4 py-3 backdrop-blur md:px-8">
        <div className="flex items-center justify-between gap-4">
          <Link className="flex items-center gap-3 font-black lg:hidden" href="/"><span className="grid h-9 w-9 place-items-center rounded-lg bg-brand-sky"><AcademicCapIcon className="h-5 w-5"/></span>Hamasah Exam</Link>
          <div className="hidden min-w-0 lg:block"><p className="truncate text-sm font-bold text-slate-400">{session.user.full_name}</p><p className="truncate text-sm font-black capitalize">{session.user.role.replace("_"," ")}</p></div>
          <div className="flex items-center gap-3"><LanguageSwitcher/><button aria-label={t("logout")} className="grid h-10 w-10 place-items-center rounded-lg text-slate-500 hover:bg-slate-100" onClick={logout} title={t("logout")}><ArrowRightStartOnRectangleIcon className="h-5 w-5 rtl:rotate-180"/></button></div>
        </div>
      </header>
      <div className="mx-auto max-w-7xl px-4 py-8 md:px-8">{children(session)}</div>
    </div>
  </main>
}

function NavEntry({item,pathname,collapsed,soon}:{item:NavItem;pathname:string;collapsed:boolean;soon:string}){const Icon=item.icon;const active=item.href==="/admin"?pathname===item.href:pathname.startsWith(item.href);const base=`flex items-center rounded-lg px-3 py-2.5 text-sm font-bold ${collapsed?"justify-center":"gap-3"}`;const className=`${base} ${active?"bg-brand-blue text-white":"text-slate-600 hover:bg-slate-100"}`;if(item.enabled)return <Link className={className} href={item.href} title={collapsed?item.label:undefined}><Icon className="h-5 w-5 shrink-0"/>{!collapsed&&item.label}</Link>;return <div className={`${base} text-slate-400`} title={collapsed?`${item.label} - ${soon}`:undefined}><Icon className="h-5 w-5 shrink-0"/>{!collapsed&&<><span className="flex-1">{item.label}</span><span className="text-[10px] uppercase">{soon}</span></>}</div>}
