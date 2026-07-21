import{apiFetch}from"./api-client";
export type QuestionType="single_answer"|"multiple_answer"|"true_false"|"matching"|"ordering";export type Difficulty="easy"|"medium"|"hard";
export type Category={id:string;parent_id?:string;slug:string;name_ar:string;name_en:string;name_id:string;is_active:boolean;created_at?:string;updated_at?:string};
export type CategoryInput={parent_id?:string|null;slug:string;name_ar:string;name_en:string;name_id:string;is_active?:boolean};
export type Option={id?:string;text:string;image_url?:string;is_correct?:boolean;match_text?:string;correct_position?:number};
export type Question={id:string;category_id:string;type:QuestionType;difficulty:Difficulty;status:string;language:string;stem:string;stem_image_url?:string;explanation:string;weight:number;options:Option[];created_at:string;updated_at?:string};
export type QuestionInput=Omit<Question,"id"|"status"|"created_at"|"updated_at">;
export type QuestionPage={items:Question[];total:number;limit:number;offset:number};
export type AuditLog={id:string;entity_type:"question"|"category";entity_id:string;action:string;actor_id:string;before_data?:unknown;after_data?:unknown;created_at:string};
export type ImportRow={row:number;valid:boolean;errors:string[];question:QuestionInput};
export type ImportPreview={rows:ImportRow[];valid_count:number;error_count:number};
export const questionBank={
  categories:(includeInactive=false)=>apiFetch<{items:Category[]}>(`/question-bank/categories${includeInactive?"?include_inactive=true":""}`),
  createCategory:(body:CategoryInput)=>apiFetch<Category>("/question-bank/categories",{method:"POST",body:JSON.stringify(body)}),
  updateCategory:(id:string,body:CategoryInput)=>apiFetch<Category>(`/question-bank/categories/${id}`,{method:"PUT",body:JSON.stringify(body)}),
  questions:(query="")=>apiFetch<QuestionPage>(`/question-bank/questions${query}`),
  question:(id:string)=>apiFetch<Question>(`/question-bank/questions/${id}`),
  createQuestion:(body:QuestionInput)=>apiFetch<Question>("/question-bank/questions",{method:"POST",body:JSON.stringify(body)}),
  updateQuestion:(id:string,body:QuestionInput)=>apiFetch<Question>(`/question-bank/questions/${id}`,{method:"PUT",body:JSON.stringify(body)}),
  upload:(file:File)=>{const body=new FormData();body.append("file",file);return apiFetch<{url:string;filename:string;size:number}>("/media/upload",{method:"POST",body})},
  archive:(id:string)=>apiFetch<void>(`/question-bank/questions/${id}`,{method:"DELETE"}),
  unarchive:(id:string)=>apiFetch<void>(`/question-bank/questions/${id}/unarchive`,{method:"POST"}),
  duplicate:(id:string)=>apiFetch<Question>(`/question-bank/questions/${id}/duplicate`,{method:"POST"}),
  auditLogs:(query="")=>apiFetch<{items:AuditLog[]}>(`/question-bank/audit-logs${query}`),
  importPreview:(file:File)=>{const body=new FormData();body.append("file",file);return apiFetch<ImportPreview>("/question-bank/imports/preview",{method:"POST",body})},
  importCommit:(rows:ImportRow[])=>apiFetch<ImportPreview>("/question-bank/imports/commit",{method:"POST",body:JSON.stringify({rows})})
};
