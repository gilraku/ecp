import { cookies } from "next/headers";

export interface SessionUser {
  id: string;
  email: string;
  name: string;
  roles: string[];
  department_ids: string[];
}

interface JwtPayload {
  user_id: string;
  email: string;
  roles: string[];
  department_ids: string[];
  name?: string;
  exp: number;
}

function decodeJwtPayload(token: string): JwtPayload | null {
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return null;
    // Base64url → base64 → decode
    const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/");
    const json = Buffer.from(base64, "base64").toString("utf-8");
    return JSON.parse(json) as JwtPayload;
  } catch {
    return null;
  }
}

export async function getSession(): Promise<SessionUser | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get("ecp_session")?.value;
  if (!token) return null;

  const payload = decodeJwtPayload(token);
  if (!payload) return null;

  // Check expiry
  if (payload.exp * 1000 < Date.now()) return null;

  return {
    id: payload.user_id,
    email: payload.email,
    name: payload.name ?? payload.email,
    roles: payload.roles ?? [],
    department_ids: payload.department_ids ?? [],
  };
}

export function getPrimaryRole(roles: string[]): string {
  const priority = ["SUPER_ADMIN", "ADMIN", "REVIEWER", "AUDITOR", "PIC", "VENDOR"];
  return priority.find((r) => roles.includes(r)) ?? roles[0] ?? "PIC";
}
