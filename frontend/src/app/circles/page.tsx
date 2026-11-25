"use client";

import React, { Suspense, useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import {
  ArrowUp,
  ChevronDown,
  Hash,
  Menu,
  MessageSquare,
  Pin,
  Plus,
  Send,
  X,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  Channel,
  CircleDTO,
  CommentNodeDTO,
  DiscussionThreadDTO,
} from "@/lib/types";
import { AppShell } from "@/components/AppShell";
import { CommentTree } from "@/components/CommentTree";
import { TibebBorderBand } from "@/components/TibebBrand";

function CirclesInner() {
  const router = useRouter();
  const params = useSearchParams();
  const { user, hasRole } = useAuth();

  const [circles, setCircles] = useState<CircleDTO[]>([]);
  const [activeCircle, setActiveCircle] = useState<CircleDTO | null>(null);
  const [activeChannel, setActiveChannel] = useState<Channel | null>(null);
  const [threads, setThreads] = useState<DiscussionThreadDTO[]>([]);
  const [expandedThreadId, setExpandedThreadId] = useState<string | null>(null);
  const [threadComments, setThreadComments] = useState<Record<string, CommentNodeDTO[]>>({});

  const [mobileDrawerOpen, setMobileDrawerOpen] = useState(false);
  const [newThreadOpen, setNewThreadOpen] = useState(false);
  const [newTitle, setNewTitle] = useState("");
  const [newBody, setNewBody] = useState("");
  const [quickMessage, setQuickMessage] = useState("");

  // Create Circle / Channel modals
  const [newCircleOpen, setNewCircleOpen] = useState(false);
  const [circleName, setCircleName] = useState("");
  const [circleDesc, setCircleDesc] = useState("");
  const [newChannelName, setNewChannelName] = useState("");
  const [addingChannel, setAddingChannel] = useState(false);

  const loadCircles = useCallback(async () => {
    const res = await apiFetch<{ circles: CircleDTO[] }>("/circles");
    const list = res.circles || [];
    setCircles(list);
    if (list.length > 0) {
      const slugParam = params.get("circle");
      const pick = list.find((c) => c.slug === slugParam) || list[0];
      setActiveCircle(pick);
      if (pick.channels?.length > 0) {
        const disc = pick.channels.find((ch) => ch.slug === "discussion") || pick.channels[0];
        setActiveChannel(disc);
      }
    }
  }, [params]);

  useEffect(() => {
    loadCircles().catch(() => {});
  }, [loadCircles]);

  const loadThreads = useCallback(async (channelId: string) => {
    const res = await apiFetch<{ threads: DiscussionThreadDTO[] }>(
      `/channels/${channelId}/threads`
    );
    setThreads(res.threads || []);
  }, []);

  useEffect(() => {
    if (activeChannel) {
      loadThreads(activeChannel.id).catch(() => {});
      setExpandedThreadId(null);
    }
  }, [activeChannel, loadThreads]);

  const loadThreadReplies = async (threadId: string) => {
    const res = await apiFetch<{ comments: CommentNodeDTO[] }>(`/threads/${threadId}/comments`);
    setThreadComments((prev) => ({ ...prev, [threadId]: res.comments || [] }));
  };

  const toggleExpandThread = (threadId: string) => {
    if (expandedThreadId === threadId) {
      setExpandedThreadId(null);
    } else {
      setExpandedThreadId(threadId);
      loadThreadReplies(threadId);
    }
  };

  const handleToggleJoin = async (circle: CircleDTO) => {
    if (!user) return router.push("/login");
    const res = await apiFetch<{ is_member: boolean }>(`/circles/${circle.slug}/join`, {
      method: "POST",
    });
    const updated = {
      ...circle,
      is_member: res.is_member,
      members_count: circle.members_count + (res.is_member ? 1 : -1),
    };
    setActiveCircle(updated);
    setCircles((prev) => prev.map((c) => (c.id === circle.id ? updated : c)));
  };

  const handleCreateThread = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return router.push("/login");
    if (!activeChannel || !newTitle.trim() || !newBody.trim()) return;
    await apiFetch(`/channels/${activeChannel.id}/threads`, {
      method: "POST",
      body: JSON.stringify({ title: newTitle.trim(), body: newBody.trim() }),
    });
    setNewTitle("");
    setNewBody("");
    setNewThreadOpen(false);
    loadThreads(activeChannel.id);
  };

  const handleQuickPost = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return router.push("/login");
    if (!activeChannel || !quickMessage.trim()) return;
    const text = quickMessage.trim();
    const title = text.length > 80 ? text.slice(0, 77) + "…" : text;
    await apiFetch(`/channels/${activeChannel.id}/threads`, {
      method: "POST",
      body: JSON.stringify({ title, body: text }),
    });
    setQuickMessage("");
    loadThreads(activeChannel.id);
  };

  const handleUpvoteThread = async (threadId: string) => {
    if (!user) return router.push("/login");
    const res = await apiFetch<{ upvoted: boolean }>(`/threads/${threadId}/upvote`, {
      method: "POST",
    });
    setThreads((prev) =>
      prev.map((t) =>
        t.id === threadId
          ? { ...t, is_upvoted: res.upvoted, upvotes_count: t.upvotes_count + (res.upvoted ? 1 : -1) }
          : t
      )
    );
  };

  const handleCreateCircle = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!circleName.trim()) return;
    await apiFetch("/circles", {
      method: "POST",
      body: JSON.stringify({ name: circleName.trim(), description: circleDesc.trim() }),
    });
    setCircleName("");
    setCircleDesc("");
    setNewCircleOpen(false);
    loadCircles();
  };

  const handleCreateChannel = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeCircle || !newChannelName.trim()) return;
    await apiFetch(`/circles/${activeCircle.slug}/channels`, {
      method: "POST",
      body: JSON.stringify({ name: newChannelName.trim() }),
    });
    setNewChannelName("");
    setAddingChannel(false);
    loadCircles();
  };

  return (
    <AppShell>
      <div className="max-w-7xl mx-auto px-0 sm:px-6 pt-0 sm:pt-6">
        <div className="sm:tibeb-card overflow-hidden grid grid-cols-1 lg:grid-cols-12 min-h-[calc(100dvh-11rem)]">
          {/* Desktop Left Espresso Circle Rail + Channels Sidebar (Page 18) */}
          <div className="hidden lg:flex lg:col-span-3 border-r border-[#1E1914]/20">
            {/* Dark Rail */}
            <div className="w-16 bg-[#1C1713] py-4 flex flex-col items-center gap-3 shrink-0">
              <span className="font-display font-bold text-[#FAF6EE] text-lg mb-1">Tb</span>
              {circles.map((ci) => {
                const selected = activeCircle?.id === ci.id;
                return (
                  <button
                    key={ci.id}
                    type="button"
                    onClick={() => {
                      setActiveCircle(ci);
                      setActiveChannel(ci.channels?.[0] || null);
                    }}
                    title={ci.name}
                    className={`w-11 h-11 rounded-xl font-bold text-xs text-white transition cursor-pointer ${
                      selected ? "ring-2 ring-[#FAF6EE] scale-105" : "opacity-80 hover:opacity-100"
                    }`}
                    style={{ backgroundColor: ci.accent_color || "#B55029" }}
                  >
                    {ci.initials}
                  </button>
                );
              })}
              {(hasRole("curator") || hasRole("writer")) && (
                <button
                  type="button"
                  onClick={() => setNewCircleOpen(true)}
                  title="Create a new circle"
                  className="w-11 h-11 rounded-xl border border-[#FAF6EE]/30 text-[#FAF6EE] hover:bg-white/10 flex items-center justify-center cursor-pointer mt-1"
                >
                  <Plus className="w-5 h-5" />
                </button>
              )}
            </div>

            {/* Channel List */}
            <div className="flex-1 bg-[#F6F0E4] p-4 flex flex-col">
              {activeCircle && (
                <>
                  <h2 className="font-display text-lg font-bold leading-snug">
                    {activeCircle.name}
                  </h2>
                  <p className="text-xs text-[#5C5349] mt-0.5 mb-3">
                    {activeCircle.is_member ? "Member" : "Open circle"} ·{" "}
                    {activeCircle.members_count} members
                  </p>
                  <TibebBorderBand height={7} className="rounded mb-4" />

                  <div className="space-y-1 flex-1">
                    {activeCircle.channels?.map((ch) => {
                      const active = activeChannel?.id === ch.id;
                      return (
                        <button
                          key={ch.id}
                          type="button"
                          onClick={() => setActiveChannel(ch)}
                          className={`w-full text-left px-3 py-2.5 rounded-xl text-sm font-medium flex items-center gap-1.5 transition cursor-pointer ${
                            active
                              ? "bg-[#FBF8F1] border border-[#1E1914]/60 text-[#1E1914] font-semibold shadow-xs"
                              : "text-[#5C5349] hover:bg-[#EFE7D6] hover:text-[#1E1914]"
                          }`}
                        >
                          <Hash className="w-3.5 h-3.5 opacity-70" />
                          <span className="truncate">{ch.name}</span>
                        </button>
                      );
                    })}
                  </div>

                  {(hasRole("curator") || hasRole("writer")) && (
                    <div className="pt-3 border-t border-[#1E1914]/15">
                      {!addingChannel ? (
                        <button
                          type="button"
                          onClick={() => setAddingChannel(true)}
                          className="text-xs font-semibold text-[#B55029] hover:underline inline-flex items-center gap-1 cursor-pointer"
                        >
                          <Plus className="w-3.5 h-3.5" /> Add channel
                        </button>
                      ) : (
                        <form onSubmit={handleCreateChannel} className="flex gap-1.5">
                          <input
                            value={newChannelName}
                            onChange={(e) => setNewChannelName(e.target.value)}
                            placeholder="channel-name"
                            className="tibeb-input !min-h-[36px] !text-xs !px-2.5"
                          />
                          <button className="btn-ink !min-h-[36px] !px-2.5 !text-xs">Add</button>
                        </form>
                      )}
                    </div>
                  )}
                </>
              )}
            </div>
          </div>

          {/* Center Discussion Area (Pages 10 & 18) */}
          <div className="lg:col-span-6 bg-[#F6F0E4] flex flex-col">
            {/* Header Bar */}
            <div className="px-4 sm:px-6 py-4 border-b border-[#1E1914]/15 flex items-center justify-between gap-3 bg-[#FBF8F1]/60">
              <div className="min-w-0">
                <p className="lg:hidden text-xs font-bold text-[#B55029] truncate">
                  {activeCircle?.name}
                </p>
                <h1 className="font-display text-xl sm:text-2xl font-bold flex items-center gap-1.5 truncate">
                  <Hash className="w-5 h-5 text-[#B55029] shrink-0" />
                  {activeChannel?.name || "discussion"}
                </h1>
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <button
                  type="button"
                  onClick={() => setMobileDrawerOpen(true)}
                  className="lg:hidden btn-outline !min-h-[40px] !px-3.5 !text-sm"
                >
                  <Menu className="w-4 h-4" />
                  Channels
                </button>
                <button
                  type="button"
                  onClick={() => (user ? setNewThreadOpen((v) => !v) : router.push("/login"))}
                  className="btn-clay !min-h-[40px] !px-4 !text-sm"
                >
                  Start a thread
                </button>
              </div>
            </div>

            {/* New Thread Composer */}
            {newThreadOpen && (
              <form
                onSubmit={handleCreateThread}
                className="m-4 sm:m-5 tibeb-card p-5 space-y-3"
              >
                <input
                  required
                  value={newTitle}
                  onChange={(e) => setNewTitle(e.target.value)}
                  placeholder="Thread prompt or question…"
                  className="tibeb-input font-semibold"
                />
                <textarea
                  required
                  rows={3}
                  value={newBody}
                  onChange={(e) => setNewBody(e.target.value)}
                  placeholder="Add context, a draft excerpt, or what you'd love feedback on…"
                  className="tibeb-input !min-h-[90px]"
                />
                <div className="flex justify-end gap-2">
                  <button
                    type="button"
                    onClick={() => setNewThreadOpen(false)}
                    className="btn-outline !min-h-[40px]"
                  >
                    Cancel
                  </button>
                  <button type="submit" className="btn-clay !min-h-[40px]">
                    Post thread
                  </button>
                </div>
              </form>
            )}

            {/* Threads Feed */}
            <div className="flex-1 p-4 sm:p-6 space-y-3.5 overflow-y-auto">
              {threads.map((t) => {
                const expanded = expandedThreadId === t.id;
                return (
                  <div key={t.id} className="tibeb-card p-4 sm:p-5">
                    <div className="flex items-start gap-3.5">
                      {/* Upvote box matching Page 18 */}
                      <button
                        type="button"
                        onClick={() => handleUpvoteThread(t.id)}
                        className={`w-12 py-2 rounded-xl border flex flex-col items-center justify-center shrink-0 transition cursor-pointer ${
                          t.is_upvoted
                            ? "border-[#B55029] bg-[#B55029]/10 text-[#B55029]"
                            : "border-[#1E1914]/40 bg-[#F6F0E4] text-[#1E1914] hover:border-[#1E1914]"
                        }`}
                      >
                        <ArrowUp className="w-4 h-4" />
                        <span className="text-xs font-bold mt-0.5">{t.upvotes_count}</span>
                      </button>

                      <div className="flex-1 min-w-0">
                        <div className="flex flex-wrap items-center gap-1.5 text-xs text-[#5C5349] mb-1">
                          <span className="font-semibold text-[#1E1914]">
                            {t.author.display_name}
                          </span>
                          {t.is_pinned && (
                            <span className="inline-flex items-center gap-1 text-[#B55029] font-semibold">
                              · <Pin className="w-3 h-3" /> pinned
                            </span>
                          )}
                        </div>

                        <h3 className="font-display text-lg sm:text-xl font-bold leading-snug text-[#1E1914]">
                          {t.title}
                        </h3>
                        <p className="text-sm text-[#4B4239] mt-1.5 leading-relaxed whitespace-pre-wrap">
                          {t.body}
                        </p>

                        {t.linked_article && (
                          <Link
                            href={`/articles/${t.linked_article.slug}`}
                            className="mt-2.5 inline-flex items-center gap-1.5 text-xs font-semibold px-3 py-1.5 rounded-lg bg-[#EFE7D6] text-[#252E5B] hover:underline"
                          >
                            Linked essay: {t.linked_article.title} →
                          </Link>
                        )}

                        <div className="mt-3">
                          <button
                            type="button"
                            onClick={() => toggleExpandThread(t.id)}
                            className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#B55029] hover:underline cursor-pointer py-1"
                          >
                            <MessageSquare className="w-3.5 h-3.5" />
                            {expanded
                              ? "Hide replies"
                              : `${t.replies_count} ${t.replies_count === 1 ? "reply" : "replies"} · Open thread`}
                            <ChevronDown
                              className={`w-3.5 h-3.5 transition-transform ${
                                expanded ? "rotate-180" : ""
                              }`}
                            />
                          </button>
                        </div>
                      </div>
                    </div>

                    {expanded && (
                      <div className="mt-4 pt-4 border-t border-[#1E1914]/15">
                        <CommentTree
                          comments={threadComments[t.id] || []}
                          postEndpoint={`/threads/${t.id}/comments`}
                          onChanged={() => {
                            loadThreadReplies(t.id);
                            if (activeChannel) loadThreads(activeChannel.id);
                          }}
                          placeholder="Reply to this thread…"
                        />
                      </div>
                    )}
                  </div>
                );
              })}

              {threads.length === 0 && (
                <div className="text-center py-12 text-sm text-[#5C5349]">
                  No threads in #{activeChannel?.name} yet. Start the first conversation!
                </div>
              )}
            </div>

            {/* Bottom Quick Message / Thread Bar (Pages 10 & 18) */}
            <form
              onSubmit={handleQuickPost}
              className="p-3.5 sm:p-4 border-t border-[#1E1914]/15 bg-[#FBF8F1] flex items-center gap-2.5"
            >
              <input
                value={quickMessage}
                onChange={(e) => setQuickMessage(e.target.value)}
                placeholder={`Post to #${activeChannel?.name || "discussion"}…`}
                className="tibeb-input"
              />
              <button type="submit" className="btn-ink shrink-0">
                <Send className="w-4 h-4" />
                Send
              </button>
            </form>
          </div>

          {/* Right Info Sidebar (Page 18) */}
          <aside className="hidden lg:block lg:col-span-3 border-l border-[#1E1914]/20 bg-[#F6F0E4] p-5 space-y-4">
            {activeCircle && (
              <>
                <div className="tibeb-card p-5">
                  <h3 className="font-display text-lg font-bold mb-1.5">About</h3>
                  <p className="text-sm text-[#5C5349] leading-relaxed">
                    {activeCircle.description}
                  </p>
                </div>

                <div className="rounded-2xl bg-[#252E5B] text-[#FAF6EE] p-5">
                  <h3 className="font-display text-lg font-bold mb-1.5">Circle Membership</h3>
                  <p className="text-xs text-[#D4DACB] leading-relaxed mb-4">
                    Join to start threads, share drafts, and surface this circle’s essays in your
                    personalized feed.
                  </p>
                  <button
                    type="button"
                    onClick={() => handleToggleJoin(activeCircle)}
                    className="w-full min-h-[42px] rounded-xl bg-[#FAF6EE] text-[#1E1914] font-semibold text-sm hover:bg-white transition cursor-pointer"
                  >
                    {activeCircle.is_member ? "Joined ✓ (Leave)" : "Join free"}
                  </button>
                </div>
              </>
            )}
          </aside>
        </div>
      </div>

      {/* Mobile Circles & Channels Drawer */}
      {mobileDrawerOpen && (
        <div
          className="lg:hidden fixed inset-0 z-50 bg-black/50 flex"
          onClick={() => setMobileDrawerOpen(false)}
        >
          <div
            className="w-80 max-w-[85vw] bg-[#F6F0E4] h-full p-5 overflow-y-auto"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between mb-4">
              <h2 className="font-display text-xl font-bold">Circles & Channels</h2>
              <button onClick={() => setMobileDrawerOpen(false)} className="p-2">
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="space-y-4">
              {circles.map((ci) => (
                <div key={ci.id} className="tibeb-card p-3.5">
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-display font-bold">{ci.name}</span>
                    <button
                      onClick={() => handleToggleJoin(ci)}
                      className="text-xs font-semibold text-[#B55029]"
                    >
                      {ci.is_member ? "Joined" : "Join"}
                    </button>
                  </div>
                  <div className="space-y-1">
                    {ci.channels?.map((ch) => (
                      <button
                        key={ch.id}
                        onClick={() => {
                          setActiveCircle(ci);
                          setActiveChannel(ch);
                          setMobileDrawerOpen(false);
                        }}
                        className={`w-full text-left px-3 py-2 rounded-lg text-sm flex items-center gap-1.5 ${
                          activeChannel?.id === ch.id
                            ? "bg-[#1E1914] text-[#FAF6EE]"
                            : "hover:bg-[#E8DEC9]"
                        }`}
                      >
                        <Hash className="w-3.5 h-3.5" />
                        {ch.name}
                      </button>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* New Circle Modal */}
      {newCircleOpen && (
        <div
          className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4"
          onClick={() => setNewCircleOpen(false)}
        >
          <form
            onSubmit={handleCreateCircle}
            onClick={(e) => e.stopPropagation()}
            className="tibeb-card w-full max-w-md p-6 space-y-4"
          >
            <h2 className="font-display text-2xl font-bold">Start a new Circle</h2>
            <input
              required
              value={circleName}
              onChange={(e) => setCircleName(e.target.value)}
              placeholder="Circle name (e.g. Addis Designers)"
              className="tibeb-input"
            />
            <textarea
              rows={3}
              value={circleDesc}
              onChange={(e) => setCircleDesc(e.target.value)}
              placeholder="What gathers readers here?"
              className="tibeb-input !min-h-[84px]"
            />
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setNewCircleOpen(false)}
                className="btn-outline"
              >
                Cancel
              </button>
              <button type="submit" className="btn-clay">
                Create Circle
              </button>
            </div>
          </form>
        </div>
      )}
    </AppShell>
  );
}

export default function CirclesPage() {
  return (
    <Suspense fallback={<div className="min-h-dvh bg-[#F6F0E4]" />}>
      <CirclesInner />
    </Suspense>
  );
}
