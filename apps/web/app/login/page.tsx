import { LoginForm } from "@/features/auth/components/login-form";
import { redirect } from "next/navigation";
import { cookies } from "next/headers";

export default async function LoginPage() {
  const cookieStore = await cookies();
  if (cookieStore.has("ecp_session")) {
    redirect("/dashboard");
  }
  return (
    <div className="flex min-h-screen items-center justify-center bg-background">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center">
          <h1 className="text-2xl font-semibold">Environmental Compliance</h1>
          <p className="text-sm text-muted-foreground mt-1">PT Adaro Indonesia</p>
        </div>
        <LoginForm />
      </div>
    </div>
  );
}
