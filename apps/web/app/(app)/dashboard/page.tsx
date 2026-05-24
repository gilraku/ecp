import { getSession, getPrimaryRole } from "@/lib/session";
import { redirect } from "next/navigation";

export default async function DashboardPage() {
  const session = await getSession();
  if (!session) redirect("/login");

  const role = getPrimaryRole(session.roles);

  return (
    <div>
      <h1 className="text-2xl font-semibold">Dashboard</h1>
      <p className="text-muted-foreground mt-1">
        Selamat datang, {session.name}. Role: {role.toLowerCase().replace("_", " ")}.
      </p>
    </div>
  );
}
