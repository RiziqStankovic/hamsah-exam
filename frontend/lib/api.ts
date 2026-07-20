const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export type Health = {
  status: string;
  service: string;
  environment: string;
  dependencies: Record<string, string>;
};

export async function getHealth(): Promise<Health | null> {
  try {
    const response = await fetch(`${API_URL}/health`, { cache: "no-store" });
    if (!response.ok) return null;
    return response.json() as Promise<Health>;
  } catch {
    return null;
  }
}

