"use client";
import{useEffect,useMemo,useState}from"react";
import{useParams,useRouter,useSearchParams}from"next/navigation";
import{Attempt,AttemptDetail,AttemptQuestion,ViolationType,portalExams}from"@/lib/portal-exams";
import{getSession}from"@/lib/auth-api";

type Answers=Record<string,number|number[]>;
type AttemptLocalState={answers?:Answers;flagged?:Record<string,boolean>;current?:number;tutorialDone?:boolean};

export function AttemptPage(){
  const{id}=useParams<{id:string}>();
  const router=useRouter();
  const searchParams=useSearchParams();
  const[detail,setDetail]=useState<AttemptDetail|null>(null);
  const[answers,setAnswers]=useState<Answers>({});
  const[current,setCurrent]=useState(0);
  const[flagged,setFlagged]=useState<Record<string,boolean>>({});
  const[result,setResult]=useState<Attempt|null>(null);
  const[error,setError]=useState("");
  const[submitting,setSubmitting]=useState(false);
  const[acknowledgedWarning,setAcknowledgedWarning]=useState("");
  const[showTutorial,setShowTutorial]=useState(false);
  const[securityWarning,setSecurityWarning]=useState("");
  const[violationCount,setViolationCount]=useState(0);
  const[now,setNow]=useState(Date.now());

  useEffect(()=>{
    const s=getSession();
    if(!s){router.replace("/login");return}
    portalExams.attempt(id).then(d=>{
      const local=loadAttemptState(id);
      setDetail(d);
      setAnswers({...d.answers,...local.answers});
      setFlagged(local.flagged||{});
      setCurrent(Math.min(d.questions.length-1,Math.max(0,local.current||0)));
      setShowTutorial(searchParams.get("tutorial")==="1"&&!local.tutorialDone);
      if(d.attempt.status!=="in_progress")setResult(d.attempt);
    }).catch(e=>setError(e instanceof Error?e.message:"Gagal memuat attempt"));
  },[id,router,searchParams]);

  useEffect(()=>{
    const x=setInterval(()=>setNow(Date.now()),1000);
    return()=>clearInterval(x);
  },[]);

  useEffect(()=>{
    if(!detail||result)return;
    saveAttemptState(id,{answers,flagged,current,tutorialDone:!showTutorial});
  },[answers,flagged,current,detail,id,result,showTutorial]);

  useEffect(()=>{
    if(!detail||result||detail.attempt.status!=="in_progress")return;
    const x=setTimeout(()=>portalExams.save(id,answers).catch(()=>{}),700);
    return()=>clearTimeout(x);
  },[answers,detail,id,result]);

  useEffect(()=>{
    if(result)removeAttemptState(id);
  },[id,result]);

  useEffect(()=>{
    if(!detail||result||showTutorial||detail.attempt.status!=="in_progress")return;
    const log=(type:ViolationType,note:string,metadata:Record<string,unknown>={})=>{
      setSecurityWarning(note);
      portalExams.violation(id,type,note,{...metadata,client_time:new Date().toISOString()}).then(s=>setViolationCount(s.total)).catch(()=>{});
    };
    const enterFullscreen=()=>{const el=document.documentElement;if(!document.fullscreenElement&&el.requestFullscreen)el.requestFullscreen().catch(()=>setSecurityWarning("Silakan masuk mode fullscreen untuk melanjutkan ujian."))};
    enterFullscreen();
    const onVisibility=()=>{if(document.visibilityState==="hidden")log("tab_switch","Terdeteksi berpindah tab/aplikasi.")};
    const onBlur=()=>log("window_blur","Jendela ujian kehilangan fokus.");
    const onFullscreen=()=>{if(!document.fullscreenElement)log("fullscreen_exit","Anda keluar dari fullscreen. Masuk fullscreen kembali untuk melanjutkan.")};
    const block=(type:ViolationType,note:string)=>(e:Event)=>{e.preventDefault();log(type,note)};
    const onKey=(e:KeyboardEvent)=>{
      const key=e.key.toLowerCase();
      const dev=e.key==="F12"||(e.ctrlKey&&e.shiftKey&&["i","j","c"].includes(key));
      const print=e.ctrlKey&&key==="p";
      if(dev){e.preventDefault();log("devtools_shortcut","Shortcut developer tools diblokir.",{key:e.key})}
      if(print){e.preventDefault();log("print_shortcut","Shortcut print diblokir saat ujian.",{key:e.key})}
    };
    const blockCopy=block("copy","Copy diblokir saat ujian.");
    const blockCut=block("cut","Cut diblokir saat ujian.");
    const blockPaste=block("paste","Paste diblokir saat ujian.");
    const blockContext=block("context_menu","Klik kanan/context menu diblokir saat ujian.");
    document.addEventListener("visibilitychange",onVisibility);
    window.addEventListener("blur",onBlur);
    document.addEventListener("fullscreenchange",onFullscreen);
    document.addEventListener("copy",blockCopy);
    document.addEventListener("cut",blockCut);
    document.addEventListener("paste",blockPaste);
    document.addEventListener("contextmenu",blockContext);
    document.addEventListener("keydown",onKey);
    return()=>{
      document.removeEventListener("visibilitychange",onVisibility);
      window.removeEventListener("blur",onBlur);
      document.removeEventListener("fullscreenchange",onFullscreen);
      document.removeEventListener("copy",blockCopy);
      document.removeEventListener("cut",blockCut);
      document.removeEventListener("paste",blockPaste);
      document.removeEventListener("contextmenu",blockContext);
      document.removeEventListener("keydown",onKey);
    };
  },[detail,id,result,showTutorial]);

  const remaining=detail?new Date(detail.attempt.ends_at).getTime()-now:0;

  useEffect(()=>{
    if(detail&&!result&&remaining<=0)finish(false);
  },[detail,result,remaining]);

  async function finish(confirmFirst=true){
    if(submitting||result)return;
    if(confirmFirst){
      const unanswered=detail?.questions.map((q,i)=>isAnswered(answers[q.id])?null:i+1).filter((n):n is number=>n!==null)??[];
      const marked=detail?.questions.map((q,i)=>flagged[q.id]?i+1:null).filter((n):n is number=>n!==null)??[];
      const warnings=[
        unanswered.length>0?`Masih ada ${unanswered.length} soal belum terisi:\n${unanswered.join(", ")}`:"",
        marked.length>0?`Masih ada ${marked.length} soal ditandai/flag:\n${marked.join(", ")}`:""
      ].filter(Boolean).join("\n\n");
      if(warnings&&acknowledgedWarning!==warnings){
        alert(`${warnings}\n\nKlik Submit sekali lagi jika tetap ingin mengirim ujian.`);
        setAcknowledgedWarning(warnings);
        return;
      }
      if(!warnings&&!confirm("Selesaikan dan kirim jawaban sekarang?"))return;
    }
    setSubmitting(true);
    setError("");
    try{
      await portalExams.save(id,answers);
      const attempt=await portalExams.submit(id);
      setResult(attempt);
      setDetail(current=>current?{...current,attempt}:current);
    }catch(e){
      setError(e instanceof Error?e.message:"Gagal submit");
    }finally{
      setSubmitting(false);
    }
  }

  function move(delta:number){
    if(!detail)return;
    setCurrent(v=>Math.min(detail.questions.length-1,Math.max(0,v+delta)));
  }

  function startRealExam(){
    document.documentElement.requestFullscreen?.().catch(()=>{});
    setShowTutorial(false);
    saveAttemptState(id,{answers,flagged,current,tutorialDone:true});
  }

  if(!detail)return <main className="grid min-h-screen place-items-center bg-brand-paper text-slate-500">{error||"Memuat ujian..."}</main>;
  if(result)return <ResultPage attempt={result} back={()=>router.push("/dashboard")}/>;
  if(showTutorial)return <main className="min-h-screen bg-slate-50 text-brand-navy"><ExamHeader detail={detail} remaining={remaining}/><TutorialExamLayout detail={detail} remaining={remaining} onStart={startRealExam}/></main>;
  const q=detail.questions[current];
  return <main className="min-h-screen select-none bg-slate-50 text-brand-navy" onCopy={e=>e.preventDefault()} onCut={e=>e.preventDefault()} onPaste={e=>e.preventDefault()} onContextMenu={e=>e.preventDefault()}><ExamHeader detail={detail} remaining={remaining}/>{securityWarning&&<div className="mx-auto mt-4 max-w-7xl px-4"><button className="w-full rounded-xl bg-amber-50 p-3 text-start text-sm font-bold text-amber-800" onClick={()=>setSecurityWarning("")}>⚠ {securityWarning}{violationCount>0?` Total pelanggaran tercatat: ${violationCount}.`:""}</button></div>}{error&&<div className="mx-auto mt-4 max-w-7xl px-4"><button className="w-full rounded-xl bg-red-50 p-3 text-start text-sm text-red-700" onClick={()=>setError("")}>{error}</button></div>}<section className="mx-auto grid max-w-7xl gap-5 px-4 py-6 lg:grid-cols-[260px_1fr_190px]"><QuestionNav questions={detail.questions} current={current} answers={answers} flagged={flagged} setCurrent={setCurrent} finish={()=>finish(true)} remaining={remaining} submitting={submitting}/><QuestionPanel question={q} answer={answers[q.id]} setAnswer={v=>setAnswers(prev=>({...prev,[q.id]:v}))} clear={()=>setAnswers(prev=>{const next={...prev};delete next[q.id];return next})} next={()=>move(1)} prev={()=>move(-1)} isFirst={current===0} isLast={current===detail.questions.length-1} finish={()=>finish(true)} submitting={submitting}/><QuestionMeta index={current} total={detail.questions.length} question={q} saved={isAnswered(answers[q.id])} flagged={!!flagged[q.id]} toggleFlag={()=>setFlagged(prev=>({...prev,[q.id]:!prev[q.id]}))}/></section></main>;
}

function TutorialExamLayout({detail,remaining,onStart}:{detail:AttemptDetail;remaining:number;onStart:()=>void}){const[answer,setAnswer]=useState<number|null>(null);const flagged=true;const fakeQuestion=useMemo<AttemptQuestion>(()=>({id:"tutorial",position:1,points:1,snapshot:{stem:"Contoh soal: 2 + 2 = ...",type:"single_answer",options:[{text:"3"},{text:"4"},{text:"5"}]} }),[]);return <section className="mx-auto grid max-w-7xl gap-5 px-4 py-6 lg:grid-cols-[260px_1fr_190px]"><aside className="rounded-xl border bg-white p-4"><h2 className="text-center font-bold">Navigasi soal</h2><p className="mt-2 text-center text-sm text-slate-500">Contoh tampilan ujian</p><div className="mt-5 grid grid-cols-6 gap-2"><button className="relative h-8 rounded bg-brand-blue text-xs font-bold text-white"><span>1</span>{flagged&&<span className="absolute -right-1 -top-1 grid h-4 w-4 place-items-center rounded-full bg-amber-400 text-[10px] leading-none text-amber-950 shadow" aria-label="Ditandai">⚑</span>}</button></div><button onClick={onStart} className="mt-8 w-full rounded-xl bg-emerald-600 px-4 py-3 text-sm font-bold text-white">Mulai ujian sebenarnya</button><p className="mt-4 text-center text-sm"><span className="font-bold">{formatTime(remaining)}</span><br/>الوقت المتبقي</p></aside><section><article className="rounded bg-teal-50 p-6 shadow-sm" dir="rtl"><p className="mb-2 text-xs font-black uppercase tracking-[.22em] text-brand-blue" dir="ltr">Tutorial singkat</p><p className="whitespace-pre-wrap text-lg font-bold">{fakeQuestion.snapshot.stem}</p><div className="mt-8 space-y-4">{fakeQuestion.snapshot.options?.map((o,i)=><label className="flex cursor-pointer items-center gap-3" key={o.text}><input type="radio" name="tutorial-question" checked={answer===i} onChange={()=>setAnswer(i)}/><span>{o.text}</span></label>)}</div><button type="button" className="mt-6 text-sm font-bold text-teal-700" onClick={()=>setAnswer(null)}>Clear my choice</button></article>{answer!==null&&<p className={`mt-4 rounded-xl p-3 text-sm font-bold ${answer===1?"bg-emerald-50 text-emerald-700":"bg-amber-50 text-amber-700"}`}>{answer===1?"Benar. Di ujian asli jawaban disimpan otomatis dan tetap aman saat refresh/koneksi putus.":"Ini hanya contoh. Saat ujian asli, pilih jawaban paling tepat."}</p>}<div className="mt-8 flex flex-wrap justify-between gap-3"><button disabled className="rounded bg-slate-600 px-4 py-2 font-bold text-white opacity-40">Previous page</button><button className="rounded bg-brand-blue px-4 py-2 font-bold text-white" onClick={onStart}>Mulai ujian sebenarnya</button></div></section><QuestionMeta index={0} total={detail.questions.length||1} question={fakeQuestion} saved={answer!==null} flagged={flagged} toggleFlag={()=>{}}/></section>}
function ExamHeader({detail,remaining}:{detail:AttemptDetail;remaining:number}){return <header className="border-b bg-white"><div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 px-4 py-4"><div><p className="text-sm text-slate-400">Hamasah Exam</p><h1 className="mt-1 text-xl font-black">Attempt Ujian</h1></div><div className="rounded-xl bg-slate-100 px-4 py-2 text-center"><p className="text-xs font-bold text-slate-500">Sisa waktu</p><p className="font-black text-brand-navy">{formatTime(remaining)}</p></div></div></header>}
function QuestionNav({questions,current,answers,flagged,setCurrent,finish,remaining,submitting}:{questions:AttemptQuestion[];current:number;answers:Record<string,unknown>;flagged:Record<string,boolean>;setCurrent:(n:number)=>void;finish:()=>void;remaining:number;submitting:boolean}){const answered=questions.filter(q=>isAnswered(answers[q.id])).length;return <aside className="rounded-xl border bg-white p-4"><h2 className="text-center font-bold">Navigasi soal</h2><p className="mt-2 text-center text-sm text-slate-500">{answered}/{questions.length} terjawab</p><div className="mt-5 grid grid-cols-6 gap-2">{questions.map((q,i)=><button key={q.id} onClick={()=>setCurrent(i)} className={`relative h-8 rounded text-xs font-bold ${i===current?"bg-brand-blue text-white":isAnswered(answers[q.id])?"bg-emerald-500 text-white":"bg-slate-600 text-white"}`}><span>{i+1}</span>{flagged[q.id]&&<span className="absolute -right-1 -top-1 grid h-4 w-4 place-items-center rounded-full bg-amber-400 text-[10px] leading-none text-amber-950 shadow" aria-label="Ditandai">⚑</span>}</button>)}</div><button disabled={submitting} onClick={finish} className="mt-8 w-full rounded-xl bg-emerald-600 px-4 py-3 text-sm font-bold text-white disabled:opacity-50">{submitting?"Mengirim...":"Submit ujian"}</button><p className="mt-4 text-center text-sm"><span className="font-bold">{formatTime(remaining)}</span><br/>الوقت المتبقي</p></aside>}
function QuestionPanel({question,answer,setAnswer,clear,next,prev,isFirst,isLast,finish,submitting}:{question:AttemptQuestion;answer:number|number[]|undefined;setAnswer:(v:number|number[])=>void;clear:()=>void;next:()=>void;prev:()=>void;isFirst:boolean;isLast:boolean;finish:()=>void;submitting:boolean}){return <section><article className="rounded bg-teal-50 p-6 shadow-sm" dir="rtl"><p className="whitespace-pre-wrap text-lg font-bold">{question.snapshot.stem}</p>{question.snapshot.stem_image_url&&<img className="mt-5 max-h-72 rounded-xl object-contain" src={question.snapshot.stem_image_url} alt=""/>}<div className="mt-8 space-y-4">{question.snapshot.options?.map((o,i)=><label className="flex cursor-pointer items-center gap-3" key={i}><input type={question.snapshot.type==="multiple_answer"?"checkbox":"radio"} name={question.id} checked={checked(answer,i)} onChange={e=>setAnswer(nextValue(question.snapshot.type,answer,i,e.target.checked))}/><span className="space-y-2">{o.text&&<span className="block">{o.text}</span>}{o.image_url&&<img className="max-h-40 rounded-lg object-contain" src={o.image_url} alt=""/>}</span></label>)}</div><button type="button" className="mt-6 text-sm font-bold text-teal-700" onClick={clear}>Clear my choice</button></article><div className="mt-8 flex flex-wrap justify-between gap-3"><button disabled={isFirst} className="rounded bg-slate-600 px-4 py-2 font-bold text-white disabled:opacity-40" onClick={prev}>Previous page</button>{isLast?<button disabled={submitting} className="rounded bg-emerald-600 px-4 py-2 font-bold text-white disabled:opacity-50" onClick={finish}>{submitting?"Mengirim...":"Submit & selesai"}</button>:<button className="rounded bg-teal-500 px-4 py-2 font-bold text-white" onClick={next}>Next page</button>}</div></section>}
function QuestionMeta({index,total,question,saved,flagged,toggleFlag}:{index:number;total:number;question:AttemptQuestion;saved:boolean;flagged:boolean;toggleFlag:()=>void}){return <aside className="rounded bg-slate-100 p-4 text-sm"><p className="font-bold">Question {index+1} / {total}</p><p className="mt-3">{saved?"Answer saved":"Not answered"}</p><p className="mt-2">Marked out of {question.points.toFixed(2)}</p><button className={`mt-4 font-bold ${flagged?"text-amber-700":"text-slate-500"}`} onClick={toggleFlag}>⚑ Flag question</button></aside>}
function ResultPage({attempt,back}:{attempt:Attempt;back:()=>void}){const score=attempt.score??0;const passed=Boolean(attempt.passed);return <main className="grid min-h-screen place-items-center bg-brand-paper p-4 text-brand-navy"><section className="w-full max-w-2xl rounded-3xl bg-white p-8 text-center shadow-card">{passed&&<Certificate score={score} attempt={attempt}/>}<p className={`text-sm font-black uppercase tracking-[.22em] ${passed?"text-emerald-600":"text-red-600"}`}>{passed?"Lulus":"Belum lulus"}</p><h1 className="mt-3 text-4xl font-black">Nilai {score.toFixed(2)}</h1><p className="mt-3 text-slate-500">Jawaban sudah dikirim. {passed?"Selamat, sertifikat tersedia karena nilai memenuhi passing grade.":"Nilai belum memenuhi passing grade."}</p><button className="mt-8 rounded-xl bg-brand-blue px-5 py-3 font-bold text-white" onClick={back}>Kembali ke dashboard</button></section></main>}
function Certificate({score,attempt}:{score:number;attempt:Attempt}){return <div className="mb-8 rounded-3xl border-4 border-emerald-200 bg-emerald-50 p-6"><p className="text-xs font-black uppercase tracking-[.3em] text-emerald-700">Certificate of Completion</p><h2 className="mt-3 text-3xl font-black text-emerald-900">Sertifikat Kelulusan</h2><p className="mt-3 text-sm text-emerald-800">Peserta dinyatakan lulus ujian dengan nilai</p><p className="mt-2 text-5xl font-black text-emerald-700">{score.toFixed(2)}</p><p className="mt-4 text-xs text-emerald-700">No. {attempt.id.slice(0,8).toUpperCase()} • {new Date(attempt.submitted_at||Date.now()).toLocaleDateString("id-ID")}</p></div>}
function checked(value:number|number[]|undefined,index:number){return Array.isArray(value)?value.includes(index):value===index}
function nextValue(type:string,value:number|number[]|undefined,index:number,on:boolean){if(type!=="multiple_answer")return index;const list=Array.isArray(value)?value:[];return on?[...list,index]:list.filter(x=>x!==index)}
function isAnswered(value:unknown){return Array.isArray(value)?value.length>0:value!==undefined}
function formatTime(ms:number){const s=Math.max(0,Math.floor(ms/1000));const h=Math.floor(s/3600);const m=Math.floor(s%3600/60);const x=s%60;return `${h}:${String(m).padStart(2,"0")}:${String(x).padStart(2,"0")}`}
function storageKey(id:string){return `hamasah-exam-attempt:${id}`}
function loadAttemptState(id:string):AttemptLocalState{if(typeof window==="undefined")return{};try{return JSON.parse(localStorage.getItem(storageKey(id))||"{}") as AttemptLocalState}catch{return{}}}
function saveAttemptState(id:string,next:AttemptLocalState){if(typeof window==="undefined")return;try{localStorage.setItem(storageKey(id),JSON.stringify({...loadAttemptState(id),...next}))}catch{}}
function removeAttemptState(id:string){if(typeof window==="undefined")return;try{localStorage.removeItem(storageKey(id))}catch{}}
