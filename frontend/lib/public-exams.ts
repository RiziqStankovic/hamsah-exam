import{PortalExam}from"./portal-exams";
const API_URL=process.env.NEXT_PUBLIC_API_URL??"http://localhost:8080/api/v1";
export type PublicExamPage={items:PortalExam[];total:number;limit:number;offset:number};
export async function publicExams(query=""){try{const r=await fetch(`${API_URL}/public/exams${query}`,{cache:"no-store"});if(!r.ok)return{items:[],total:0,limit:20,offset:0};return r.json() as Promise<PublicExamPage>}catch{return{items:[],total:0,limit:20,offset:0}}}
