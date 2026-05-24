import { ThemeToggle } from "@/components/theme-toggle";
import { UserMenu } from "@/components/user-menu";

interface HeaderProps {
  userName?: string;
  userEmail?: string;
  userRole?: string;
}

export function Header({ userName, userEmail, userRole }: HeaderProps) {
  return (
    <header className="flex h-14 items-center justify-between border-b bg-card px-6">
      <div />
      <div className="flex items-center gap-2">
        <ThemeToggle />
        {userName && userEmail && userRole && (
          <UserMenu name={userName} email={userEmail} role={userRole} />
        )}
      </div>
    </header>
  );
}
