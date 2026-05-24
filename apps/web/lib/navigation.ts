export type UserRole = "SUPER_ADMIN" | "ADMIN" | "PIC" | "REVIEWER" | "AUDITOR" | "VENDOR";

export interface NavItem {
  label: string;
  href: string;
  icon: string; // lucide icon name as string
}

export const NAV_BY_ROLE: Record<UserRole, NavItem[]> = {
  SUPER_ADMIN: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Inspections", href: "/inspections", icon: "ClipboardList" },
    { label: "Submissions", href: "/submissions", icon: "FileCheck" },
    { label: "Master Data", href: "/master-data", icon: "Database" },
    { label: "Audit Log", href: "/audit-log", icon: "History" },
  ],
  ADMIN: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Inspections", href: "/inspections", icon: "ClipboardList" },
    { label: "Submissions", href: "/submissions", icon: "FileCheck" },
    { label: "Master Data", href: "/master-data", icon: "Database" },
  ],
  PIC: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Inspections", href: "/inspections", icon: "ClipboardList" },
    { label: "Submissions", href: "/submissions", icon: "FileCheck" },
  ],
  REVIEWER: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Submissions", href: "/submissions", icon: "FileCheck" },
  ],
  AUDITOR: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Audit Log", href: "/audit-log", icon: "History" },
  ],
  VENDOR: [
    { label: "Dashboard", href: "/dashboard", icon: "LayoutDashboard" },
    { label: "Inspections", href: "/inspections", icon: "ClipboardList" },
  ],
};
