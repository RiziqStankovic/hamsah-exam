import{apiFetch}from"./api-client";
import{ParticipantStatus}from"./participants";
export type Teacher={id:string;email:string;full_name:string;role:"teacher";status:ParticipantStatus;preferred_locale:string;email_verified_at?:string;created_at:string;enrollment_count:number;attempt_count:number;last_attempt_at?:string};
export const teachers={
  list:(query="")=>apiFetch<{items:Teacher[];total:number;limit:number;offset:number}>(`/admin/teachers${query}`),
  create:(body:{email:string;password:string;full_name:string;locale:string})=>apiFetch<Teacher>("/admin/teachers",{method:"POST",body:JSON.stringify(body)}),
  setStatus:(id:string,status:ParticipantStatus)=>apiFetch<Teacher>(`/admin/teachers/${id}/status`,{method:"PATCH",body:JSON.stringify({status})})
};
