"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  ClipboardList,
  FileCheck,
  Database,
  History,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { NAV_BY_ROLE, type UserRole, type NavItem } from "@/lib/navigation";

const ICON_MAP: Record<string, LucideIcon> = {
  LayoutDashboard,
  ClipboardList,
  FileCheck,
  Database,
  History,
};

// Placeholder: role will come from session in F3/F4
const PLACEHOLDER_ROLE: UserRole = "ADMIN";

function NavLink({ item, active }: { item: NavItem; active: boolean }) {
  const Icon = ICON_MAP[item.icon] ?? LayoutDashboard;
  return (
    <Link
      href={item.href}
      className={cn(
        "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
        active
          ? "bg-primary text-primary-foreground"
          : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
      )}
    >
      <Icon className="h-4 w-4 shrink-0" />
      {item.label}
    </Link>
  );
}

export function Sidebar() {
  const pathname = usePathname();
  const items = NAV_BY_ROLE[PLACEHOLDER_ROLE];

  return (
    <aside className="flex w-56 shrink-0 flex-col border-r bg-card">
      <div className="flex h-14 items-center border-b px-4">
        <span className="text-sm font-semibold leading-tight">
          ECP<br />
          <span className="text-xs text-muted-foreground font-normal">PT Adaro Indonesia</span>
        </span>
      </div>
      <nav className="flex-1 space-y-1 p-3">
        {items.map((item) => (
          <NavLink key={item.href} item={item} active={pathname === item.href} />
        ))}
      </nav>
    </aside>
  );
}
