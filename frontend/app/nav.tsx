"use client";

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
    <nav className="flex gap-4 border-b border-neutral-300 py-3 dark:border-neutral-700">
      {links.map(({ href, label }) => (
        <Link
          key={href}
          href={href}
          aria-current={pathname === href ? "page" : undefined}
          className="aria-[current=page]:font-semibold aria-[current=page]:underline"
        >
          {label}
        </Link>
      ))}
      <button onClick={logout} className="ml-auto cursor-pointer">
        Đăng xuất
      </button>
    </nav>
  );
}
