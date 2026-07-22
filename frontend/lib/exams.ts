import{apiFetch}from"./api-client";
export type ExamMode="scheduled"|"anytime";export type ExamStatus="draft"|"published"|"closed"|"archived";
export type ExamQuestion={question_id:string;position:number;points:number};
export type AutoSelect={enabled:boolean;category_id:string;difficulty:string;type:string;count:number};
export type Exam={id:string;title_ar:string;title_en:string;title_id:string;description:string;cover_image_url:string;duration_minutes:number;passing_grade:number;price_cents:number;participant_quota?:number;mode:ExamMode;scheduled_start_at?:string;scheduled_end_at?:string;status:ExamStatus;randomize_questions:boolean;randomize_options:boolean;violation_flag_threshold:number;question_count:number;created_at:string;updated_at:string};
export type ExamInput=Omit<Exam,"id"|"question_count"|"created_at"|"updated_at">&{questions:ExamQuestion[];auto_select?:AutoSelect};
export type PreviewQuestion={ID:string;Stem:string;Type:string;Difficulty:string;CategoryID:string;Position:number;Points:number};
export type ExamPreview={exam:Exam;questions:PreviewQuestion[]};
export type ExamDetail={exam:Exam;questions:ExamQuestion[]};
export const exams={
  list:(query="")=>apiFetch<{items:Exam[];total:number;limit:number;offset:number}>(`/exams${query}`),
  create:(body:ExamInput)=>apiFetch<Exam>("/exams",{method:"POST",body:JSON.stringify(body)}),
  get:(id:string)=>apiFetch<ExamDetail>(`/exams/${id}`),
  preview:(id:string)=>apiFetch<ExamPreview>(`/exams/${id}/preview`),
  update:(id:string,body:ExamInput)=>apiFetch<Exam>(`/exams/${id}`,{method:"PUT",body:JSON.stringify(body)}),
  duplicate:(id:string)=>apiFetch<Exam>(`/exams/${id}/duplicate`,{method:"POST"}),
  delete:(id:string)=>apiFetch<void>(`/exams/${id}`,{method:"DELETE"}),
  setStatus:(id:string,status:ExamStatus)=>apiFetch<Exam>(`/exams/${id}/status`,{method:"PATCH",body:JSON.stringify({status})})
};
