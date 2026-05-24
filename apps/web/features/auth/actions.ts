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
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), 10_000);
  try {
    const res = await fetch(`${API_BASE}/api/v1/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password }),
      cache: "no-store",
      signal: controller.signal,
    });
    clearTimeout(timeoutId);

    if (!res.ok) {
      const body = (await res.json().catch(() => ({}))) as ApiErrorBody;
      return { error: body.error?.message ?? "Login gagal" };
    }

    // Backend sets ecp_session cookie via Set-Cookie header.
    // Forward it to the browser through Next.js cookies() API.
    const setCookieHeaders = res.headers.getSetCookie();
    if (setCookieHeaders.length > 0) {
      const cookieStore = await cookies();
      setCookieHeaders.forEach((segment) => {
        const semiIdx = segment.indexOf(";");
        const nameValue = semiIdx === -1 ? segment : segment.slice(0, semiIdx);
        const attrs = semiIdx === -1 ? [] : segment.slice(semiIdx + 1).split(";");
        const eqIdx = nameValue.indexOf("=");
        if (eqIdx === -1) return;
        const name = nameValue.slice(0, eqIdx).trim();
        const value = nameValue.slice(eqIdx + 1).trim();
        if (!name || !value) return;
        const attrsMap: Record<string, string | boolean> = {};
        attrs.forEach((a) => {
          const aeq = a.indexOf("=");
          const k = (aeq === -1 ? a : a.slice(0, aeq)).trim().toLowerCase();
          const v: string | boolean = aeq === -1 ? true : a.slice(aeq + 1).trim();
          if (k) attrsMap[k] = v;
        });
        cookieStore.set(name, value, {
          httpOnly: true,
          sameSite: "lax",
          secure: attrsMap["secure"] === true,
          path: typeof attrsMap["path"] === "string" ? attrsMap["path"] : "/",
          maxAge: typeof attrsMap["max-age"] === "string" ? Number(attrsMap["max-age"]) : undefined,
        });
      });
    }

    redirect("/dashboard");
  } catch (err: unknown) {
    clearTimeout(timeoutId);
    if (err instanceof Error && err.name === "AbortError") {
      return { error: "Koneksi timeout. Coba lagi." };
    }
    throw err;
  }
}

export async function logoutAction(): Promise<void> {
  const cookieStore = await cookies();
  const session = cookieStore.get("ecp_session");

  await fetch(`${API_BASE}/api/v1/auth/logout`, {
    method: "POST",
    headers: session ? { Cookie: `ecp_session=${session.value}` } : {},
    cache: "no-store",
  }).catch((err: unknown) => {
    console.error("logout backend call failed", err instanceof Error ? err.message : err);
  });

  cookieStore.delete("ecp_session");
  cookieStore.delete("ecp_refresh");
  redirect("/login");
}
