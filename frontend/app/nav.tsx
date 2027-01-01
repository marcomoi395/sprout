"use client";

import { Button } from "@/components/ui/button";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { api } from "./api";

const links = [
  { href: "/", label: "Ôn tập" },
  { href: "/words", label: "Từ vựng" },
];

export function Nav() {
  const pathname = usePathname();
  if (pathname === "/login") return null;

  async function logout() {
    try {
      await api("/logout", "POST");
      // Full page load on purpose: it discards page state kept from the previous user.
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination
      location.assign("/login");
    } catch (err) {
      alert((err as Error).message);
    }
  }

  return (
    <nav className="flex items-center gap-4 border-b py-3 text-sm">
      {links.map(({ href, label }) => (
        <Link
          key={href}
          href={href}
          aria-current={pathname === href ? "page" : undefined}
          className="text-muted-foreground aria-[current=page]:font-semibold aria-[current=page]:text-foreground aria-[current=page]:underline underline-offset-4"
        >
          {label}
        </Link>
      ))}
      <Button variant="ghost" size="sm" onClick={logout} className="ml-auto">
        Đăng xuất
      </Button>
    </nav>
  );
}
