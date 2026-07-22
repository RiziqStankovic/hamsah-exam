import{apiFetch}from"./api-client";
export type AdminStats={total_participants:number;active_participants:number;pending_participants:number;suspended_participants:number;enrolled_participants:number;not_enrolled_participants:number;active_enrollments:number;published_exams:number;active_attempts:number;submitted_attempts:number;passed_attempts:number};
export type RunningAttempt={attempt_id:string;exam_id:string;exam_title:string;participant_id:string;participant_name:string;participant_email:string;started_at:string;ends_at:string};
export type SettingsSummary={app_name:string;storage:string;payment_mode:string;auto_migrate:boolean;upload_enabled:boolean};
export type ExamReportRow={attempt_id:string;exam_id:string;exam_title:string;participant_id:string;participant_name:string;participant_email:string;attempt_number:number;status:string;started_at:string;ends_at:string;submitted_at?:string;score?:number;passed?:boolean;payment_status:string;amount_cents:number;created_by_id:string;created_by_name:string};
export type ViolationReportRow={attempt_id:string;exam_id:string;exam_title:string;participant_id:string;participant_name:string;participant_email:string;attempt_status:string;started_at:string;submitted_at?:string;total:number;tab_switch:number;window_blur:number;fullscreen_exit:number;blocked_action:number;flagged:boolean;notes:string;last_occurred_at:string};
export const adminApi={
  stats:()=>apiFetch<AdminStats>("/admin/stats"),
  runningAttempts:()=>apiFetch<{items:RunningAttempt[]}>("/admin/monitoring/running-attempts"),
  examReports:()=>apiFetch<{items:ExamReportRow[]}>("/admin/reports/exam-attempts"),
  violationReports:()=>apiFetch<{items:ViolationReportRow[]}>("/admin/reports/violations"),
  settings:()=>apiFetch<SettingsSummary>("/admin/settings")
};
