import{apiFetch}from"./api-client";
export type PortalExam={id:string;enrollment_id?:string;gateway_order_id?:string;gateway_token?:string;payment_redirect_url?:string;title_ar:string;title_en:string;title_id:string;description:string;cover_image_url:string;duration_minutes:number;passing_grade:number;price_cents:number;amount_cents:number;mode:string;scheduled_start_at?:string;scheduled_end_at?:string;violation_flag_threshold:number;question_count:number;enrolled:boolean;enrollment_status?:string;payment_status?:string;can_start:boolean;start_blocked_reason?:string;attempt_id?:string;attempt_status?:string;attempt_score?:number;attempt_passed?:boolean;attempt_count:number};
export type Attempt={id:string;exam_id:string;status:string;started_at:string;ends_at:string;submitted_at?:string;score?:number;passed?:boolean;violation_flag_threshold:number;server_time:string};
export type AttemptQuestion={id:string;position:number;points:number;snapshot:{stem:string;stem_image_url?:string;type:string;options:{text:string;image_url?:string}[]}};
export type AttemptDetail={attempt:Attempt;questions:AttemptQuestion[];answers:Record<string,number|number[]>};
export type AttemptHistory={id:string;exam_id:string;title_ar:string;title_en:string;title_id:string;status:string;started_at:string;ends_at:string;submitted_at?:string;score?:number;passed?:boolean;attempt_number:number;duration_minutes:number};
export type ViolationType="tab_switch"|"window_blur"|"fullscreen_exit"|"copy"|"cut"|"paste"|"context_menu"|"devtools_shortcut"|"print_shortcut";
export type ViolationSummary={attempt_id:string;total:number;by_type:Record<string,number>;flagged:boolean;flag_threshold:number};
export type EnrollResult={exam:PortalExam;requires_payment:boolean;redirect_url?:string;token?:string};
export type PaymentStatus={exam:PortalExam;paid:boolean;gateway_status?:string;gateway_status_error?:string};
export type Certificate={id:string;exam_id:string;attempt_id:string;participant_id:string;participant_name:string;participant_email:string;exam_title:string;score:number;certificate_no:string;status:string;verify_url:string;file_url:string;issued_at:string};
export const portalExams={
  list:()=>apiFetch<{items:PortalExam[];total:number}>("/portal/exams"),
  history:()=>apiFetch<{items:AttemptHistory[]}>("/portal/history"),
  certificates:()=>apiFetch<{items:Certificate[]}>("/portal/certificates"),
  enroll:(id:string)=>apiFetch<EnrollResult>(`/portal/exams/${id}/enroll`,{method:"POST"}),
  paymentStatus:(orderID:string)=>apiFetch<PaymentStatus>(`/portal/payments/${orderID}/status`),
  start:(id:string)=>apiFetch<AttemptDetail>(`/portal/exams/${id}/start`,{method:"POST"}),
  attempt:(id:string)=>apiFetch<AttemptDetail>(`/portal/attempts/${id}`),
  save:(id:string,answers:Record<string,number|number[]>)=>apiFetch<void>(`/portal/attempts/${id}/answers`,{method:"PATCH",body:JSON.stringify({answers})}),
  submit:(id:string)=>apiFetch<Attempt>(`/portal/attempts/${id}/submit`,{method:"POST"}),
  violation:(id:string,type:ViolationType,note:string,metadata:Record<string,unknown>={})=>apiFetch<ViolationSummary>(`/portal/attempts/${id}/violations`,{method:"POST",body:JSON.stringify({type,note,metadata})})
};
