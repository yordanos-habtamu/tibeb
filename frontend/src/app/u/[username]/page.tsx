"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { Download, Lock, LogOut } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  ArticleCardDTO,
  CircleDTO,
  CuratedCollectionDTO,
  UserDTO,
  WriterSubscriptionDTO,
  WriterSubscriptionPlanDTO,
} from "@/lib/types";
import { AppShell } from "@/components/AppShell";
import { PDFDownloadSheet } from "@/components/PDFDownloadSheet";
import { SubscribePaywallCard } from "@/components/SubscribePaywallCard";
import { UserAvatar } from "@/components/TibebBrand";

export default function PublicProfilePage() {
  const params = useParams();
  const username = String(params.username || "");
  const router = useRouter();
  const { user: me, logout } = useAuth();

  const [profile, setProfile] = useState<UserDTO | null>(null);
  const [articles, setArticles] = useState<ArticleCardDTO[]>([]);
  const [collections, setCollections] = useState<CuratedCollectionDTO[]>([]);
  const [circles, setCircles] = useState<CircleDTO[]>([]);
  const [followers, setFollowers] = useState(0);
  const [isFollowing, setIsFollowing] = useState(false);
  const [writerPlan, setWriterPlan] = useState<WriterSubscriptionPlanDTO | null>(null);
  const [mySub, setMySub] = useState<WriterSubscriptionDTO | null>(null);
  const [subCounts, setSubCounts] = useState({ total: 0, paid: 0 });
  const [tab, setTab] = useState<"posts" | "curated" | "circles" | "about">("posts");
  const [pdfSheet, setPdfSheet] = useState<{ open: boolean; ids: string[]; title: string }>({
    open: false,
    ids: [],
    title: "",
  });

  const loadPlan = useCallback(() => {
    apiFetch<{
      plan: WriterSubscriptionPlanDTO;
      subscription: WriterSubscriptionDTO | null;
      total_subscribers: number;
      paid_subscribers: number;
    }>(`/writers/${username}/plan`)
      .then((res) => {
        setWriterPlan(res.plan);
        setMySub(res.subscription || null);
        setSubCounts({
          total: res.total_subscribers || 0,
          paid: res.paid_subscribers || 0,
        });
      })
      .catch(() => {});
  }, [username]);

  useEffect(() => {
    apiFetch<{
      user: UserDTO;
      articles: ArticleCardDTO[];
      collections: CuratedCollectionDTO[];
      circles: CircleDTO[];
      followers_count: number;
      is_following: boolean;
    }>(`/users/${username}`)
      .then((res) => {
        setProfile(res.user);
        setArticles(res.articles || []);
        setCollections(res.collections || []);
        setCircles(res.circles || []);
        setFollowers(res.followers_count || 0);
        setIsFollowing(res.is_following);
      })
      .catch(() => {});
    loadPlan();
  }, [username, loadPlan]);

  const toggleFollow = async () => {
    if (!me) return router.push("/login");
    const res = await apiFetch<{ following: boolean }>(`/users/${username}/follow`, {
      method: "POST",
    });
    setIsFollowing(res.following);
    setFollowers((c) => c + (res.following ? 1 : -1));
  };

  return (
    <AppShell>
      <div className="max-w-5xl mx-auto px-4 sm:px-6 pt-8">
        {!profile ? (
          <div className="tibeb-card p-10 text-center text-[#5C5349]">Loading profile…</div>
        ) : (
          <>
            {/* Writer/Curator Header matching Page 17 */}
            <div className="flex flex-wrap items-center justify-between gap-5 pb-6 border-b border-[#1E1914]/15">
              <div className="flex items-center gap-4 sm:gap-5">
                <UserAvatar
                  name={profile.display_name}
                  avatarUrl={profile.avatar_url}
                  size="lg"
                  tone="clay"
                />
                <div>
                  <h1 className="font-display text-3xl sm:text-4xl font-bold">
                    {profile.display_name}
                  </h1>
                  <p className="text-sm text-[#5C5349] mt-1 max-w-xl">
                    {profile.bio || "Reader, writer & curator on Tibeb."}
                  </p>
                  <div className="flex flex-wrap items-center gap-2 mt-2.5">
                    {profile.roles.map((r) => (
                      <span
                        key={r}
                        className="text-[11px] font-semibold uppercase tracking-wider px-2.5 py-0.5 rounded-full bg-[#EFE7D6] text-[#1E1914]"
                      >
                        {r}
                      </span>
                    ))}
                    <span className="text-xs text-[#5C5349] ml-1">
                      {followers} followers
                      {subCounts.total > 0 && ` · ${subCounts.total} subscribers`}
                    </span>
                  </div>
                </div>
              </div>

              {me?.username !== profile.username ? (
                <button
                  onClick={toggleFollow}
                  className={isFollowing ? "btn-ink" : "btn-outline"}
                >
                  {isFollowing ? "Following" : "Follow"}
                </button>
              ) : (
                <div className="flex items-center gap-2">
                  <Link href="/studio" className="btn-outline">
                    Edit profile
                  </Link>
                  <button
                    type="button"
                    onClick={async () => {
                      await logout();
                      router.push("/login");
                    }}
                    className="btn-outline text-red-700 hover:bg-red-50"
                  >
                    <LogOut className="w-4 h-4" />
                    Sign out
                  </button>
                </div>
              )}
            </div>

            {writerPlan && writerPlan.enabled && me?.username !== profile.username && (
              <div className="my-6">
                <SubscribePaywallCard
                  writer={profile}
                  plan={writerPlan}
                  subscription={mySub}
                  variant="profile"
                  onSubscribed={loadPlan}
                />
              </div>
            )}

            {/* Profile Tabs (Page 17) */}
            <div className="flex items-center gap-6 border-b border-[#1E1914]/15 mb-6 text-sm font-semibold">
              {[
                { id: "posts", label: `Posts (${articles.length})` },
                { id: "curated", label: `Curated (${collections.length})` },
                { id: "circles", label: `Circles (${circles.length})` },
                { id: "about", label: "About" },
              ].map((t) => (
                <button
                  key={t.id}
                  onClick={() => setTab(t.id as typeof tab)}
                  className={`py-3.5 border-b-2 transition cursor-pointer ${
                    tab === t.id
                      ? "border-[#B55029] text-[#B55029]"
                      : "border-transparent text-[#5C5349] hover:text-[#1E1914]"
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {tab === "posts" && (
              <div className="space-y-4">
                {articles.map((a) => (
                  <div
                    key={a.id}
                    className="tibeb-card p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                  >
                    <div>
                      <div className="flex flex-wrap items-center gap-2">
                        <Link
                          href={`/articles/${a.slug}`}
                          className="font-display text-2xl font-bold hover:text-[#B55029]"
                        >
                          {a.title}
                        </Link>
                        {a.audience === "paid" && (
                          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#252E5B]/12 text-[#252E5B] text-[11px] font-bold">
                            <Lock className="w-3 h-3" />
                            Paid
                          </span>
                        )}
                      </div>
                      <p className="text-sm text-[#5C5349] mt-1">{a.excerpt}</p>
                    </div>
                    <button
                      onClick={() => setPdfSheet({ open: true, ids: [a.id], title: a.title })}
                      className="btn-outline !min-h-[40px] shrink-0"
                    >
                      <Download className="w-4 h-4 text-[#B55029]" />
                      PDF
                    </button>
                  </div>
                ))}
                {articles.length === 0 && (
                  <p className="text-sm text-[#5C5349]">No published essays yet.</p>
                )}
              </div>
            )}

            {tab === "curated" && (
              <div className="space-y-4">
                {collections.map((c) => (
                  <div key={c.id} className="tibeb-card p-5">
                    <div className="flex items-start justify-between gap-3">
                      <div>
                        <h3 className="font-display text-xl font-bold">{c.title}</h3>
                        <p className="text-sm text-[#5C5349] mt-1">{c.description}</p>
                      </div>
                      <button
                        onClick={() =>
                          setPdfSheet({
                            open: true,
                            ids: c.items.map((it) => it.article_id),
                            title: c.title,
                          })
                        }
                        className="btn-clay !min-h-[40px] text-xs shrink-0"
                      >
                        Download Edition
                      </button>
                    </div>
                  </div>
                ))}
                {collections.length === 0 && (
                  <p className="text-sm text-[#5C5349]">No curated editions yet.</p>
                )}
              </div>
            )}

            {tab === "circles" && (
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {circles.map((ci) => (
                  <Link
                    key={ci.id}
                    href={`/circles?circle=${ci.slug}`}
                    className="tibeb-card tibeb-card-interactive p-5 block"
                  >
                    <h3 className="font-display text-xl font-bold">{ci.name}</h3>
                    <p className="text-sm text-[#5C5349] mt-1">{ci.description}</p>
                  </Link>
                ))}
              </div>
            )}

            {tab === "about" && (
              <div className="tibeb-card p-6">
                <p className="font-reading text-lg leading-relaxed">
                  {profile.bio || "No bio added yet."}
                </p>
                <p className="text-xs text-[#5C5349] mt-4">
                  Member since {new Date(profile.created_at).toLocaleDateString()}
                </p>
              </div>
            )}
          </>
        )}
      </div>

      <PDFDownloadSheet
        open={pdfSheet.open}
        onClose={() => setPdfSheet((p) => ({ ...p, open: false }))}
        articleIds={pdfSheet.ids}
        defaultTitle={pdfSheet.title}
      />
    </AppShell>
  );
}
