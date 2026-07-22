import{apiFetch}from"./api-client";
import{getSession,saveSession,Session}from"./auth-api";

export type ProfileInput={full_name:string;phone_number?:string;gender?:string;birth_date?:string;address?:string};
export async function updateMyProfile(input:ProfileInput){const user=await apiFetch<Session["user"]>("/auth/me",{method:"PATCH",body:JSON.stringify(input)});const current=getSession();if(current)saveSession({...current,user});return user}
export async function changeMyPassword(currentPassword:string,newPassword:string){return apiFetch<{message:string}>("/auth/change-password",{method:"POST",body:JSON.stringify({current_password:currentPassword,new_password:newPassword})})}
