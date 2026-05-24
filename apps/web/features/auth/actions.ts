"use server";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

interface ApiErrorBody {
  error?: {
    message?: string;
  };
}

export async function loginAction(
  email: string,
  password: string
): Promise<{ error?: string }> {
  const res = await fetch(`${API_BASE}/api/v1/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
    cache: "no-store",
  });

  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as ApiErrorBody;
    return { error: body.error?.message ?? "Login gagal" };
  }

  // Backend sets ecp_session cookie via Set-Cookie header.
  // Forward it to the browser through Next.js cookies() API.
  const setCookieHeader = res.headers.get("set-cookie");
  if (setCookieHeader) {
    const cookieStore = await cookies();
    // Forward each Set-Cookie header segment
    setCookieHeader.split(",").forEach((segment) => {
      const [nameValue, ...attrs] = segment.trim().split(";");
      const eqIdx = nameValue.indexOf("=");
      if (eqIdx === -1) return;
      const name = nameValue.slice(0, eqIdx).trim();
      const value = nameValue.slice(eqIdx + 1).trim();
      if (!name || !value) return;

      const attrsMap: Record<string, string | true> = {};
      attrs.forEach((a) => {
        const [k, ...rest] = a.trim().split("=");
        attrsMap[k.toLowerCase().trim()] = rest.length > 0 ? rest.join("=").trim() : true;
      });

      cookieStore.set(name, value, {
        httpOnly: true,
        sameSite: "lax",
        secure: attrsMap["secure"] === true,
        path: typeof attrsMap["path"] === "string" ? attrsMap["path"] : "/",
        maxAge: attrsMap["max-age"] ? Number(attrsMap["max-age"]) : undefined,
      });
    });
  }

  redirect("/dashboard");
}

export async function logoutAction(): Promise<void> {
  const cookieStore = await cookies();
  const session = cookieStore.get("ecp_session");

  await fetch(`${API_BASE}/api/v1/auth/logout`, {
    method: "POST",
    headers: session ? { Cookie: `ecp_session=${session.value}` } : {},
    cache: "no-store",
  }).catch(() => {});

  cookieStore.delete("ecp_session");
  cookieStore.delete("ecp_refresh");
  redirect("/login");
}
