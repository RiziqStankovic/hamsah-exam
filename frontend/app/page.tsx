import{getHealth}from"@/lib/api";
import{LandingPage}from"@/components/landing/LandingPage";
export default async function Home(){return <LandingPage apiReady={Boolean(await getHealth())}/>}
