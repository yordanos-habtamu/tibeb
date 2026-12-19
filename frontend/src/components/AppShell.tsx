"use client";

import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  BookMarked,
  ChevronDown,
  Compass,
  Download,
  FileText,
  Home,
  LayoutDashboard,
  LogOut,
  PenSquare,
  Search,
  Shield,
  User as UserIcon,
  Users,
  X,
} from "lucide-react";
import { useAuth } from "@/lib/auth-context";
import { TibebBorderBand, TibebLogo, UserAvatar } from "./TibebBrand";

export function AppShell({
  children,
  hideBorder = false,
  onSearch,
}: {
  children: React.ReactNode;
  hideBorder?: boolean;
  onSearch?: (q: string) => void;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, hasRole, logout, canInstallPWA, installPWA } = useAuth();
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [profileMenuOpen, setProfileMenuOpen] = useState(false);
  const profileMenuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!profileMenuOpen) return;
    const handleClickOutside = (e: MouseEvent) => {
      if (profileMenuRef.current && !profileMenuRef.current.contains(e.target as Node)) {
        setProfileMenuOpen(false);
      }
    };
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setProfileMenuOpen(false);
    };
    document.addEventListener("mousedown", handleClickOutside);
    document.addEventListener("keydown", handleEsc);
    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
      document.removeEventListener("keydown", handleEsc);
    };
  }, [profileMenuOpen]);

  const handleSignOut = async () => {
    setProfileMenuOpen(false);
    await logout();
    router.push("/login");
  };

  const submitSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (onSearch) {
      onSearch(searchQuery);
    } else {
      router.push(`/feed?q=${encodeURIComponent(searchQuery.trim())}`);
    }
    setSearchOpen(false);
  };

  const navItems = [
    { href: "/feed", label: "Home", icon: Home },
    { href: "/library", label: "Library", icon: BookMarked },
    { href: "/circles", label: "Circles", icon: Users },
    { href: user ? "/studio" : "/login", label: user ? "Studio" : "Sign in", icon: Compass },
  ];

  const isActive = (href: string) =>
    pathname === href || (href !== "/" && pathname?.startsWith(href + "/"));

  return (
    <div className="min-h-dvh flex flex-col bg-[#F6F0E4] text-[#1E1914]">
      {/* Top Desktop + Mobile Header */}
      <header className="sticky top-0 z-40 bg-[#F6F0E4]/95 backdrop-blur-md">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
          <div className="flex items-center gap-7">
            <Link href={user ? "/feed" : "/"} className="shrink-0">
              <TibebLogo size="md" />
            </Link>
            <nav className="hidden md:flex items-center gap-6 text-[15px] font-medium">
              <Link
                href="/feed"
                className={`py-1 transition-colors ${
                  isActive("/feed")
                    ? "text-[#1E1914] underline decoration-[#B55029] decoration-2 underline-offset-4 font-semibold"
                    : "text-[#5C5349] hover:text-[#1E1914]"
                }`}
              >
                Home
              </Link>
              <Link
                href="/library"
                className={`py-1 transition-colors ${
                  isActive("/library")
                    ? "text-[#1E1914] underline decoration-[#B55029] decoration-2 underline-offset-4 font-semibold"
                    : "text-[#5C5349] hover:text-[#1E1914]"
                }`}
              >
                Library
              </Link>
              <Link
                href="/circles"
                className={`py-1 transition-colors ${
                  isActive("/circles")
                    ? "text-[#1E1914] underline decoration-[#B55029] decoration-2 underline-offset-4 font-semibold"
                    : "text-[#5C5349] hover:text-[#1E1914]"
                }`}
              >
                Circles
              </Link>
              <Link
                href="/studio/templates"
                className={`py-1 transition-colors ${
                  pathname?.startsWith("/studio/templates")
                    ? "text-[#1E1914] underline decoration-[#B55029] decoration-2 underline-offset-4 font-semibold"
                    : "text-[#5C5349] hover:text-[#1E1914]"
                }`}
              >
                PDF Studio
              </Link>
              {user?.is_admin && (
                <Link
                  href="/admin"
                  className={`inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-bold transition ${
                    isActive("/admin")
                      ? "bg-[#B55029] text-[#FAF6EE]"
                      : "bg-[#252E5B] text-[#FAF6EE] hover:bg-[#1E254B]"
                  }`}
                >
                  <Shield className="w-3.5 h-3.5" />
                  Admin
                </Link>
              )}
            </nav>
          </div>

          {/* Desktop Search */}
          <form onSubmit={submitSearch} className="hidden lg:flex items-center flex-1 max-w-sm">
            <div className="relative w-full">
              <Search className="w-4 h-4 text-[#5C5349] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                value={searchQuery}
                onChange={(e) => {
                  setSearchQuery(e.target.value);
                  if (onSearch) onSearch(e.target.value);
                }}
                placeholder="Search writers, posts, circles"
                className="w-full h-10 pl-10 pr-4 rounded-xl border border-[#1E1914]/35 bg-[#FFFDF9] text-sm placeholder:text-[#7A7065] focus:outline-none focus:border-[#B55029]"
              />
            </div>
          </form>

          {/* Right Actions */}
          <div className="flex items-center gap-2.5">
            {canInstallPWA && (
              <button
                onClick={installPWA}
                className="hidden sm:inline-flex items-center gap-1.5 h-10 px-3 rounded-xl border border-[#252E5B]/35 bg-[#252E5B]/10 text-[#252E5B] text-xs font-semibold hover:bg-[#252E5B]/15 cursor-pointer"
                title="Install Tibeb as an app"
              >
                <Download className="w-3.5 h-3.5" />
                Install
              </button>
            )}

            {/* Mobile search trigger */}
            <button
              onClick={() => setSearchOpen((v) => !v)}
              className="lg:hidden btn-outline !min-h-[40px] !px-3.5 !text-sm"
              aria-label="Search"
            >
              <Search className="w-4 h-4" />
              <span className="hidden xs:inline sm:inline">Search</span>
            </button>

            {user ? (
              <>
                {user.is_admin && (
                  <Link
                    href="/admin"
                    className="md:hidden inline-flex items-center gap-1 h-10 px-3 rounded-xl bg-[#252E5B] text-[#FAF6EE] text-xs font-bold"
                    aria-label="Admin Command Center"
                  >
                    <Shield className="w-3.5 h-3.5" />
                    Admin
                  </Link>
                )}
                {hasRole("writer") && (
                  <Link
                    href="/studio/editor"
                    className="hidden sm:inline-flex btn-outline !min-h-[40px] !px-4 !text-sm"
                  >
                    <PenSquare className="w-4 h-4 text-[#B55029]" />
                    Write
                  </Link>
                )}
                <div className="relative" ref={profileMenuRef}>
                  <button
                    type="button"
                    onClick={() => setProfileMenuOpen((v) => !v)}
                    className="inline-flex items-center gap-1.5 rounded-full p-0.5 pr-1.5 ring-2 ring-transparent hover:ring-[#B55029] transition cursor-pointer"
                    aria-label="Open profile menu"
                    aria-expanded={profileMenuOpen}
                  >
                    <UserAvatar name={user.display_name} avatarUrl={user.avatar_url} size="md" tone="indigo" />
                    {user.is_admin && (
                      <span className="hidden md:inline text-[10px] font-bold uppercase tracking-wider px-1.5 py-0.5 rounded bg-[#252E5B]/12 text-[#252E5B]">
                        Admin
                      </span>
                    )}
                    <ChevronDown className="w-3.5 h-3.5 text-[#5C5349]" />
                  </button>

                  {profileMenuOpen && (
                    <div className="absolute right-0 mt-2 w-64 rounded-2xl bg-[#FFFDF9] border border-[#1E1914]/20 shadow-lg py-2 z-50">
                      <div className="px-4 py-2.5 border-b border-[#1E1914]/12">
                        <p className="text-sm font-bold text-[#1E1914] truncate">{user.display_name}</p>
                        <p className="text-xs text-[#5C5349] truncate">@{user.username}</p>
                        <div className="flex flex-wrap gap-1 mt-1.5">
                          {user.roles.map((r) => (
                            <span
                              key={r}
                              className={`text-[10px] font-bold uppercase px-1.5 py-0.5 rounded-full ${
                                r === "admin"
                                  ? "bg-[#252E5B] text-white"
                                  : "bg-[#EFE7D6] text-[#1E1914]"
                              }`}
                            >
                              {r}
                            </span>
                          ))}
                        </div>
                      </div>

                      <div className="py-1">
                        <Link
                          href={`/u/${user.username}`}
                          onClick={() => setProfileMenuOpen(false)}
                          className="flex items-center gap-2.5 px-4 py-2.5 text-sm text-[#1E1914] hover:bg-[#F6F0E4] transition"
                        >
                          <UserIcon className="w-4 h-4 text-[#5C5349]" />
                          Your profile
                        </Link>
                        <Link
                          href="/studio"
                          onClick={() => setProfileMenuOpen(false)}
                          className="flex items-center gap-2.5 px-4 py-2.5 text-sm text-[#1E1914] hover:bg-[#F6F0E4] transition"
                        >
                          <LayoutDashboard className="w-4 h-4 text-[#5C5349]" />
                          Writer Studio &amp; Analytics
                        </Link>
                        <Link
                          href="/studio/templates"
                          onClick={() => setProfileMenuOpen(false)}
                          className="flex items-center gap-2.5 px-4 py-2.5 text-sm text-[#1E1914] hover:bg-[#F6F0E4] transition"
                        >
                          <FileText className="w-4 h-4 text-[#5C5349]" />
                          PDF Template Studio
                        </Link>
                        {user.is_admin && (
                          <Link
                            href="/admin"
                            onClick={() => setProfileMenuOpen(false)}
                            className="flex items-center gap-2.5 px-4 py-2.5 text-sm font-semibold text-[#252E5B] hover:bg-[#252E5B]/8 transition"
                          >
                            <Shield className="w-4 h-4 text-[#252E5B]" />
                            Admin Command Center
                          </Link>
                        )}
                      </div>

                      <div className="pt-1 border-t border-[#1E1914]/12">
                        <button
                          type="button"
                          onClick={handleSignOut}
                          className="w-full text-left flex items-center gap-2.5 px-4 py-2.5 text-sm font-semibold text-red-700 hover:bg-red-50 transition cursor-pointer"
                        >
                          <LogOut className="w-4 h-4" />
                          Sign out
                        </button>
                      </div>
                    </div>
                  )}
                </div>
              </>
            ) : (
              <div className="flex items-center gap-2">
                <Link href="/login" className="btn-outline !min-h-[40px] !px-4 !text-sm">
                  Sign in
                </Link>
                <Link href="/register" className="hidden sm:inline-flex btn-clay !min-h-[40px] !px-4 !text-sm">
                  Create account
                </Link>
              </div>
            )}
          </div>
        </div>

        {/* Collapsible Mobile Search Bar */}
        {searchOpen && (
          <form onSubmit={submitSearch} className="lg:hidden px-4 pb-3">
            <div className="relative flex items-center gap-2">
              <Search className="w-4 h-4 text-[#5C5349] absolute left-3.5" />
              <input
                autoFocus
                value={searchQuery}
                onChange={(e) => {
                  setSearchQuery(e.target.value);
                  if (onSearch) onSearch(e.target.value);
                }}
                placeholder="Search essays, writers, circles..."
                className="tibeb-input !pl-10 !pr-10"
              />
              <button
                type="button"
                onClick={() => setSearchOpen(false)}
                className="absolute right-3 p-1 text-[#5C5349]"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          </form>
        )}

        {!hideBorder && <TibebBorderBand height={9} />}
      </header>

      {/* Main Content (with bottom padding on mobile for tab bar) */}
      <main className="flex-1 pb-6">{children}</main>

      {/* Subtle Editorial Footer */}
      <footer className="border-t border-[#1E1914]/12 bg-[#FBF8F1]/70 pb-20 md:pb-6">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 pt-5 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-[#5C5349]">
          <p>© {new Date().getFullYear()} Tibeb · ጥበብ</p>
          <div className="flex items-center gap-4 font-semibold">
            <Link href="/terms" className="hover:text-[#B55029] transition-colors">
              Terms of Service
            </Link>
            <Link href="/privacy" className="hover:text-[#B55029] transition-colors">
              Privacy Policy
            </Link>
          </div>
        </div>
      </footer>

      {/* Mobile Bottom Navigation Bar (Matching Tibeb PWA Deck Page 5 & 11) */}
      <nav
        aria-label="Mobile navigation"
        className="md:hidden fixed bottom-0 inset-x-0 z-40 bg-[#FBF8F1]/96 backdrop-blur-md border-t border-[#1E1914]/25 safe-bottom"
      >
        <div className="grid grid-cols-4 max-w-lg mx-auto">
          {navItems.map((item) => {
            const Icon = item.icon;
            const active = isActive(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex flex-col items-center justify-center min-h-[56px] gap-1 text-xs font-semibold transition-colors ${
                  active ? "text-[#B55029]" : "text-[#5C5349]"
                }`}
              >
                <Icon className="w-5 h-5" strokeWidth={active ? 2.4 : 1.9} />
                <span>{item.label === "Studio" ? "You" : item.label}</span>
              </Link>
            );
          })}
        </div>
      </nav>
    </div>
  );
}
