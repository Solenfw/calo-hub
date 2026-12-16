import {
  BookOpen,
  CheckSquare,
  Home,
  Layers,
  RefreshCw,
} from "lucide-react";

export const navigationItems = [
  { href: "/", label: "Home", mobileLabel: "Home", icon: Home },
  {
    href: "/catalog",
    label: "Online Catalog",
    mobileLabel: "Catalog",
    icon: BookOpen,
  },
  {
    href: "/convert",
    label: "Quick Convert",
    mobileLabel: "Convert",
    icon: RefreshCw,
  },
  {
    href: "/report",
    label: "Report",
    mobileLabel: "Report",
    icon: CheckSquare,
  },
  {
    href: "/categories",
    label: "Product Categories",
    mobileLabel: "Sets",
    icon: Layers,
  },
] as const;

export function isNavigationActive(pathname: string, href: string) {
  if (href === "/") {
    return pathname === "/";
  }

  return pathname === href || pathname.startsWith(`${href}/`);
}
