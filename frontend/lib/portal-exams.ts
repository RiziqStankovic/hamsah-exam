import{apiFetch}from"./api-client";
export type PortalExam={id:string;title_ar:string;title_en:string;title_id:string;description:string;cover_image_url:string;duration_minutes:number;passing_grade:number;price_cents:number;mode:string;scheduled_start_at?:string;scheduled_end_at?:string;question_count:number;enrolled:boolean;enrollment_status?:string;payment_status?:string;can_start:boolean;start_blocked_reason?:string;attempt_id?:string;attempt_status?:string;attempt_score?:number;attempt_passed?:boolean;attempt_count:number};
export type Attempt={id:string;exam_id:string;status:string;started_at:string;ends_at:string;submitted_at?:string;score?:number;passed?:boolean;server_time:string};
export type AttemptQuestion={id:string;position:number;points:number;snapshot:{stem:string;stem_image_url?:string;type:string;options:{text:string;image_url?:string}[]}};
export type AttemptDetail={attempt:Attempt;questions:AttemptQuestion[];answers:Record<string,number|number[]>};
export type AttemptHistory={id:string;exam_id:string;title_ar:string;title_en:string;title_id:string;status:string;started_at:string;ends_at:string;submitted_at?:string;score?:number;passed?:boolean;attempt_number:number;duration_minutes:number};
export const portalExams={
  list:()=>apiFetch<{items:PortalExam[];total:number}>("/portal/exams"),
  history:()=>apiFetch<{items:AttemptHistory[]}>("/portal/history"),
  enroll:(id:string)=>apiFetch<PortalExam>(`/portal/exams/${id}/enroll`,{method:"POST"}),
  start:(id:string)=>apiFetch<AttemptDetail>(`/portal/exams/${id}/start`,{method:"POST"}),
  attempt:(id:string)=>apiFetch<AttemptDetail>(`/portal/attempts/${id}`),
  save:(id:string,answers:Record<string,number|number[]>)=>apiFetch<void>(`/portal/attempts/${id}/answers`,{method:"PATCH",body:JSON.stringify({answers})}),
  submit:(id:string)=>apiFetch<Attempt>(`/portal/attempts/${id}/submit`,{method:"POST"})
};
