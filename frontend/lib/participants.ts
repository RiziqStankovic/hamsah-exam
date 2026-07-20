import{apiFetch}from"./api-client";
export type ParticipantStatus="pending_verification"|"active"|"suspended";
export type Participant={id:string;email:string;full_name:string;role:"participant";status:ParticipantStatus;preferred_locale:string;email_verified_at?:string;created_at:string;enrollment_count:number;attempt_count:number;last_attempt_at?:string;active_enrollment_count?:number;passed_attempt_count?:number};
export const participantStatuses:ParticipantStatus[]=["pending_verification","active","suspended"];
export const participantStatusLabel:Record<ParticipantStatus,string>={pending_verification:"Menunggu verifikasi",active:"Aktif",suspended:"Ditangguhkan"};
export const participants={
  list:(query="")=>apiFetch<{items:Participant[];total:number;limit:number;offset:number}>(`/admin/participants${query}`),
  get:(id:string)=>apiFetch<Participant>(`/admin/participants/${id}`),
  setStatus:(id:string,status:ParticipantStatus)=>apiFetch<Participant>(`/admin/participants/${id}/status`,{method:"PATCH",body:JSON.stringify({status})})
};
