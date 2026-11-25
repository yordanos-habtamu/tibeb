"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  FileText,
  Layers,
  LayoutDashboard,
  LogOut,
  Monitor,
  PenSquare,
  Plus,
  Settings,
  Shield,
  Trash2,
  Users,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  ArticleCardDTO,
  CuratedCollectionDTO,
  RoleName,
  SessionDTO,
  UserDTO,
} from "@/lib/types";
import { TibebBorderBand, UserAvatar } from "@/components/TibebBrand";

export default function StudioPage() {
  const router = useRouter();
  const { user, loading: authLoading, hasRole, refreshMe, logout } = useAuth();

  const [section, setSection] = useState<"overview" | "posts" | "curated" | "settings" | "admin">(
    "overview"
  );
  const [stats, setStats] = useState({
    readers: 0,
    followers: 0,
    pdf_downloads: 0,
    circle_activity: 0,
    collections_count: 0,
    templates_count: 0,
  });
  const [posts, setPosts] = useState<ArticleCardDTO[]>([]);
  const [collections, setCollections] = useState<CuratedCollectionDTO[]>([]);
  const [allArticles, setAllArticles] = useState<ArticleCardDTO[]>([]);
  const [sessions, setSessions] = useState<SessionDTO[]>([]);

  // Profile & Multi-role Settings state
  const [displayName, setDisplayName] = useState("");
  const [bio, setBio] = useState("");
  const [selectedRoles, setSelectedRoles] = useState<RoleName[]>(["reader"]);
  const [saveMsg, setSaveMsg] = useState("");

  // Curated collection creation
  const [colTitle, setColTitle] = useState("");
  const [colDesc, setColDesc] = useState("");
  const [colArticleIds, setColArticleIds] = useState<string[]>([]);

  // Admin state
  const [adminStats, setAdminStats] = useState<Record<string, number> | null>(null);
  const [adminUsers, setAdminUsers] = useState<UserDTO[]>([]);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
    }
  }, [authLoading, user, router]);

  const loadData = useCallback(async () => {
    if (!user) return;
    setDisplayName(user.display_name);
    setBio(user.bio || "");
    setSelectedRoles(user.roles.filter((r) => r !== "admin"));

    apiFetch<{ stats: typeof stats; recent_posts: ArticleCardDTO[] }>("/studio/overview")
      .then((res) => {
        setStats(res.stats);
        setPosts(res.recent_posts || []);
      })
      .catch(() => {});

    apiFetch<{ collections: CuratedCollectionDTO[] }>("/collections?mine=true")
      .then((res) => setCollections(res.collections || []))
      .catch(() => {});

    apiFetch<{ articles: ArticleCardDTO[] }>("/feed?tab=for_you")
      .then((res) => setAllArticles(res.articles || []))
      .catch(() => {});

    apiFetch<{ sessions: SessionDTO[] }>("/auth/sessions")
      .then((res) => setSessions(res.sessions || []))
      .catch(() => {});

    if (user.is_admin) {
      apiFetch<{ stats: Record<string, number> }>("/admin/stats")
        .then((res) => setAdminStats(res.stats))
        .catch(() => {});
      apiFetch<{ users: UserDTO[] }>("/admin/users")
        .then((res) => setAdminUsers(res.users || []))
        .catch(() => {});
    }
  }, [user]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleDeletePost = async (id: string) => {
    if (!confirm("Delete this post?")) return;
    await apiFetch(`/articles/${id}`, { method: "DELETE" });
    loadData();
  };

  const handleSaveProfileAndRoles = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaveMsg("");
    await apiFetch("/me/profile", {
      method: "PATCH",
      body: JSON.stringify({ display_name: displayName, bio }),
    });
    await apiFetch("/me/roles", {
      method: "PATCH",
      body: JSON.stringify({ roles: selectedRoles }),
    });
    await refreshMe();
    setSaveMsg("Profile and roles saved!");
  };

  const toggleRole = (r: RoleName) => {
    if (r === "reader") return;
    setSelectedRoles((prev) =>
      prev.includes(r) ? prev.filter((x) => x !== r) : [...prev, r]
    );
  };

  const handleCreateCollection = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!colTitle.trim()) return;
    await apiFetch("/collections", {
      method: "POST",
      body: JSON.stringify({
        title: colTitle.trim(),
        description: colDesc.trim(),
        article_ids: colArticleIds,
        is_public: true,
      }),
    });
    setColTitle("");
    setColDesc("");
    setColArticleIds([]);
    loadData();
  };

  const handleRevokeSession = async (id: string) => {
    await apiFetch(`/auth/sessions/${id}`, { method: "DELETE" });
    setSessions((prev) => prev.filter((s) => s.id !== id));
  };

  if (authLoading || !user) {
    return <div className="min-h-dvh bg-[#F6F0E4]" />;
  }

  const sidebarLinks = [
    { id: "overview", label: "Overview", icon: LayoutDashboard },
    { id: "posts", label: "Posts", icon: PenSquare },
    { id: "curated", label: "Curated", icon: Layers },
    { id: "settings", label: "Settings", icon: Settings },
    ...(user.is_admin ? [{ id: "admin", label: "Admin", icon: Shield }] : []),
  ];

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col md:flex-row">
      {/* Dark Espresso Left Studio Sidebar (Page 3) */}
      <aside className="hidden md:flex w-64 bg-[#1C1713] text-[#FAF6EE] flex-col p-6 shrink-0">
        <Link href="/feed" className="font-display text-2xl font-bold tracking-tight mb-8">
          Tibeb Studio
        </Link>

        <nav className="space-y-1.5 flex-1">
          {sidebarLinks.map((item) => {
            const Icon = item.icon;
            const active = section === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setSection(item.id as typeof section)}
                className={`w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 transition cursor-pointer ${
                  active
                    ? "text-[#E39A76] bg-white/10 font-semibold"
                    : "text-[#D4CBC0] hover:text-white hover:bg-white/5"
                }`}
              >
                <Icon className="w-4 h-4" />
                {item.label}
              </button>
            );
          })}

          <Link
            href="/studio/templates"
            className="w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 text-[#D4CBC0] hover:text-white hover:bg-white/5"
          >
            <FileText className="w-4 h-4" />
            PDF templates
          </Link>

          <Link
            href="/circles"
            className="w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 text-[#D4CBC0] hover:text-white hover:bg-white/5"
          >
            <Users className="w-4 h-4" />
            Circles
          </Link>
        </nav>

        <div className="pt-4 border-t border-white/10 space-y-2">
          <Link
            href={`/u/${user.username}`}
            className="flex items-center gap-2.5 px-2 py-1.5 rounded-lg hover:bg-white/5"
          >
            <UserAvatar name={user.display_name} size="sm" tone="clay" />
            <div className="min-w-0">
              <p className="text-xs font-semibold truncate">{user.display_name}</p>
              <p className="text-[11px] text-[#A89E92] truncate">@{user.username}</p>
            </div>
          </Link>
          <button
            onClick={async () => {
              await logout();
              router.push("/");
            }}
            className="w-full text-left px-3 py-2 rounded-lg text-xs font-semibold text-[#D4CBC0] hover:text-white hover:bg-white/5 flex items-center gap-2 cursor-pointer"
          >
            <LogOut className="w-3.5 h-3.5" />
            Sign out
          </button>
        </div>
      </aside>

      {/* Mobile Studio Header */}
      <div className="md:hidden bg-[#1C1713] text-[#FAF6EE]">
        <div className="px-4 h-14 flex items-center justify-between">
          <Link href="/feed" className="font-display text-xl font-bold">
            Tibeb Studio
          </Link>
          <div className="flex items-center gap-2">
            {hasRole("writer") && (
              <Link href="/studio/editor" className="btn-clay !min-h-[36px] !px-3 !text-xs">
                New post
              </Link>
            )}
            <Link href="/feed" className="text-xs text-[#E39A76] font-semibold px-2">
              Feed
            </Link>
          </div>
        </div>
        <div className="flex items-center gap-2 overflow-x-auto px-4 pb-3">
          {sidebarLinks.map((item) => (
            <button
              key={item.id}
              onClick={() => setSection(item.id as typeof section)}
              className={`px-3.5 py-1.5 rounded-full text-xs font-semibold shrink-0 ${
                section === item.id
                  ? "bg-[#B55029] text-white"
                  : "bg-white/10 text-[#D4CBC0]"
              }`}
            >
              {item.label}
            </button>
          ))}
          <Link
            href="/studio/templates"
            className="px-3.5 py-1.5 rounded-full text-xs font-semibold shrink-0 bg-white/10 text-[#D4CBC0]"
          >
            PDF templates
          </Link>
        </div>
        <TibebBorderBand height={7} />
      </div>

      {/* Main Studio Content */}
      <main className="flex-1 p-5 sm:p-8 lg:p-10 max-w-5xl">
        {(section === "overview" || section === "posts") && (
          <>
            <div className="flex flex-wrap items-center justify-between gap-4 mb-7">
              <div>
                <h1 className="font-display text-3xl sm:text-4xl font-bold">
                  {section === "overview" ? "Overview" : "Your posts"}
                </h1>
                <p className="text-xs text-[#5C5349] mt-1">
                  Active roles:{" "}
                  <strong className="capitalize">{user.roles.join(" · ")}</strong>
                </p>
              </div>
              <div className="flex items-center gap-2.5">
                <Link href="/studio/templates" className="btn-outline !min-h-[42px] text-sm">
                  PDF templates
                </Link>
                {hasRole("writer") ? (
                  <Link href="/studio/editor" className="btn-clay !min-h-[42px] text-sm">
                    <Plus className="w-4 h-4" />
                    New post
                  </Link>
                ) : (
                  <button
                    onClick={() => setSection("settings")}
                    className="btn-clay !min-h-[42px] text-sm"
                  >
                    Enable Writer role
                  </button>
                )}
              </div>
            </div>

            {section === "overview" && (
              <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-7">
                {[
                  { label: "Readers", value: stats.readers },
                  { label: "Followers", value: stats.followers },
                  { label: "PDF downloads", value: stats.pdf_downloads },
                  { label: "Circle activity", value: stats.circle_activity },
                ].map((k) => (
                  <div key={k.label} className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349] mb-2">{k.label}</p>
                    <p className="font-display text-3xl font-bold text-[#1E1914]">{k.value}</p>
                  </div>
                ))}
              </div>
            )}

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">Recent posts</h2>
              {posts.length === 0 ? (
                <p className="text-sm text-[#5C5349] py-4">
                  You haven’t written any posts yet.{" "}
                  {hasRole("writer") && (
                    <Link href="/studio/editor" className="text-[#B55029] font-semibold underline">
                      Start your first essay →
                    </Link>
                  )}
                </p>
              ) : (
                <div className="divide-y divide-[#1E1914]/15">
                  {posts.map((p) => (
                    <div
                      key={p.id}
                      className="py-3.5 flex flex-wrap items-center justify-between gap-3"
                    >
                      <div className="min-w-0">
                        <Link
                          href={p.status === "published" ? `/articles/${p.slug}` : `/studio/editor?id=${p.id}`}
                          className="font-semibold text-[#1E1914] hover:text-[#B55029]"
                        >
                          {p.title}
                        </Link>
                        <p className="text-xs text-[#5C5349] mt-0.5 capitalize">
                          {p.status} · {p.audience} · {p.pdf_downloads_count} PDF downloads
                        </p>
                      </div>
                      <div className="flex items-center gap-3">
                        <Link
                          href={`/studio/editor?id=${p.id}`}
                          className="text-sm font-semibold text-[#B55029] underline underline-offset-4"
                        >
                          Edit
                        </Link>
                        <button
                          onClick={() => handleDeletePost(p.id)}
                          className="text-[#5C5349] hover:text-red-700 p-1 cursor-pointer"
                          aria-label="Delete post"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </>
        )}

        {/* Curated Collections Manager (for Curators) */}
        {section === "curated" && (
          <div className="space-y-6">
            <h1 className="font-display text-3xl font-bold">Curated Editions</h1>
            {!hasRole("curator") ? (
              <div className="tibeb-card p-6">
                <p className="text-sm text-[#5C5349] mb-4">
                  Enable the <strong>Curator</strong> role in Settings to curate public collections
                  and bundled editions.
                </p>
                <button onClick={() => setSection("settings")} className="btn-clay">
                  Go to Settings & Roles
                </button>
              </div>
            ) : (
              <>
                <form onSubmit={handleCreateCollection} className="tibeb-card p-6 space-y-4">
                  <h2 className="font-display text-xl font-bold">Create a curated collection</h2>
                  <input
                    required
                    value={colTitle}
                    onChange={(e) => setColTitle(e.target.value)}
                    placeholder="Edition title (e.g. Autumn Craft Essays)"
                    className="tibeb-input"
                  />
                  <textarea
                    rows={2}
                    value={colDesc}
                    onChange={(e) => setColDesc(e.target.value)}
                    placeholder="Short curatorial introduction…"
                    className="tibeb-input !min-h-[72px]"
                  />
                  <div>
                    <p className="text-xs font-semibold text-[#5C5349] mb-2">
                      Pick essays to include:
                    </p>
                    <div className="space-y-1.5 max-h-48 overflow-y-auto">
                      {allArticles.map((a) => {
                        const checked = colArticleIds.includes(a.id);
                        return (
                          <label
                            key={a.id}
                            className="flex items-center gap-2.5 text-sm p-2 rounded-lg hover:bg-[#EFE7D6] cursor-pointer"
                          >
                            <input
                              type="checkbox"
                              checked={checked}
                              onChange={() =>
                                setColArticleIds((prev) =>
                                  checked ? prev.filter((x) => x !== a.id) : [...prev, a.id]
                                )
                              }
                              className="w-4 h-4 accent-[#B55029]"
                            />
                            <span className="font-medium">{a.title}</span>
                          </label>
                        );
                      })}
                    </div>
                  </div>
                  <button type="submit" className="btn-clay">
                    Publish collection
                  </button>
                </form>

                <div className="space-y-3">
                  {collections.map((c) => (
                    <div
                      key={c.id}
                      className="tibeb-card p-5 flex items-center justify-between gap-4"
                    >
                      <div>
                        <h3 className="font-display text-lg font-bold">{c.title}</h3>
                        <p className="text-xs text-[#5C5349]">
                          {c.items.length} essays · {c.description}
                        </p>
                      </div>
                      <button
                        onClick={async () => {
                          await apiFetch(`/collections/${c.id}`, { method: "DELETE" });
                          loadData();
                        }}
                        className="btn-outline !min-h-[38px] !px-3 text-red-700"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  ))}
                </div>
              </>
            )}
          </div>
        )}

        {/* Settings, Multi-Role Toggle & Active Sessions */}
        {section === "settings" && (
          <div className="space-y-6">
            <h1 className="font-display text-3xl font-bold">Profile, Roles & Sessions</h1>

            <form onSubmit={handleSaveProfileAndRoles} className="tibeb-card p-6 space-y-5">
              <div>
                <label className="block text-sm font-semibold mb-1.5">Display name</label>
                <input
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  className="tibeb-input"
                />
              </div>

              <div>
                <label className="block text-sm font-semibold mb-1.5">Bio</label>
                <textarea
                  rows={3}
                  value={bio}
                  onChange={(e) => setBio(e.target.value)}
                  className="tibeb-input !min-h-[84px]"
                  placeholder="Tell readers what you write or curate…"
                />
              </div>

              <div>
                <label className="block text-sm font-semibold mb-2">
                  Your Roles (you can hold all three at once)
                </label>
                <div className="flex flex-wrap gap-2.5">
                  {(["reader", "writer", "curator"] as RoleName[]).map((r) => {
                    const active = selectedRoles.includes(r);
                    return (
                      <button
                        key={r}
                        type="button"
                        onClick={() => toggleRole(r)}
                        className={`min-h-[44px] px-5 rounded-xl border text-sm font-semibold capitalize cursor-pointer transition ${
                          active
                            ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                            : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45"
                        }`}
                      >
                        {r} {r === "reader" ? "(always on)" : active ? "✓" : "+"}
                      </button>
                    );
                  })}
                </div>
              </div>

              {saveMsg && <p className="text-sm font-semibold text-emerald-800">{saveMsg}</p>}

              <div className="flex flex-wrap items-center gap-3">
                <button type="submit" className="btn-clay">
                  Save changes
                </button>
                <Link href="/onboarding" className="btn-outline">
                  Update reading topics
                </Link>
              </div>
            </form>

            {/* Active Sessions */}
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-3">Active sessions</h2>
              <div className="divide-y divide-[#1E1914]/15">
                {sessions.map((s) => (
                  <div key={s.id} className="py-3 flex items-center justify-between gap-3">
                    <div className="flex items-center gap-3 min-w-0">
                      <Monitor className="w-4 h-4 text-[#5C5349] shrink-0" />
                      <div className="min-w-0">
                        <p className="text-sm font-medium truncate">
                          {s.user_agent || "Browser session"}
                        </p>
                        <p className="text-xs text-[#5C5349]">
                          IP: {s.ip_address || "local"} · Last active{" "}
                          {new Date(s.last_active_at).toLocaleString()}
                        </p>
                      </div>
                    </div>
                    <button
                      onClick={() => handleRevokeSession(s.id)}
                      className="text-xs font-semibold text-red-700 hover:underline shrink-0 cursor-pointer"
                    >
                      Revoke
                    </button>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* Admin Panel (only accessible to ADMIN_USERNAMES in .env) */}
        {section === "admin" && user.is_admin && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-3xl font-bold">Platform Admin</h1>
              <p className="text-xs text-[#5C5349] mt-1">
                Authorized via <code>ADMIN_USERNAMES</code> in backend <code>.env</code>.
              </p>
            </div>

            {adminStats && (
              <div className="grid grid-cols-2 sm:grid-cols-3 gap-4">
                {Object.entries(adminStats).map(([k, v]) => (
                  <div key={k} className="tibeb-card p-4">
                    <p className="text-xs uppercase tracking-wider text-[#5C5349]">{k}</p>
                    <p className="font-display text-2xl font-bold mt-1">{v}</p>
                  </div>
                ))}
              </div>
            )}

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">Users & Roles</h2>
              <div className="divide-y divide-[#1E1914]/15">
                {adminUsers.map((u) => (
                  <div
                    key={u.id}
                    className="py-3 flex flex-wrap items-center justify-between gap-3"
                  >
                    <div>
                      <p className="font-semibold text-sm">
                        {u.display_name}{" "}
                        <span className="text-[#5C5349] font-normal">@{u.username}</span>
                      </p>
                      <p className="text-xs text-[#5C5349]">{u.email}</p>
                    </div>
                    <div className="flex items-center gap-1.5">
                      {u.roles.map((r) => (
                        <span
                          key={r}
                          className="text-[11px] font-semibold uppercase px-2 py-0.5 rounded-full bg-[#EFE7D6] text-[#1E1914]"
                        >
                          {r}
                        </span>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}
