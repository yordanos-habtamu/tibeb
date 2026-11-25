"use client";

import React, { useState } from "react";
import { ArrowUp, CornerDownRight, MessageSquare, Send } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { CommentNodeDTO } from "@/lib/types";
import { useAuth } from "@/lib/auth-context";
import { UserAvatar } from "./TibebBrand";

function formatAgo(iso: string) {
  const diff = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
  if (diff < 60) return "just now";
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
  return `${Math.floor(diff / 86400)}d ago`;
}

function CommentItem({
  node,
  onReply,
  onUpvote,
}: {
  node: CommentNodeDTO;
  onReply: (parentId: string, body: string) => Promise<void>;
  onUpvote: (commentId: string) => Promise<void>;
}) {
  const { user } = useAuth();
  const [replyOpen, setReplyOpen] = useState(false);
  const [replyText, setReplyText] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const submitReply = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!replyText.trim()) return;
    setSubmitting(true);
    try {
      await onReply(node.id, replyText.trim());
      setReplyText("");
      setReplyOpen(false);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className={node.depth > 0 ? "pl-4 sm:pl-6 border-l-2 border-[#1E1914]/15 mt-3" : "mt-4"}>
      <div className="bg-[#FBF8F1] border border-[#1E1914]/25 rounded-xl p-3.5 sm:p-4">
        <div className="flex items-center gap-2.5 mb-2">
          <UserAvatar
            name={node.author.display_name}
            avatarUrl={node.author.avatar_url}
            size="sm"
            tone={node.depth % 2 === 0 ? "indigo" : "clay"}
          />
          <div className="min-w-0">
            <span className="text-sm font-semibold text-[#1E1914]">{node.author.display_name}</span>
            <span className="text-xs text-[#5C5349] ml-2">· {formatAgo(node.created_at)}</span>
          </div>
        </div>

        <p className="text-[15px] leading-relaxed text-[#1E1914] whitespace-pre-wrap">{node.body}</p>

        <div className="flex items-center gap-3 mt-3">
          <button
            type="button"
            onClick={() => onUpvote(node.id)}
            className={`inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-1.5 rounded-lg border transition cursor-pointer ${
              node.is_upvoted
                ? "border-[#B55029] bg-[#B55029]/10 text-[#B55029]"
                : "border-[#1E1914]/20 text-[#5C5349] hover:border-[#1E1914]/50"
            }`}
          >
            <ArrowUp className="w-3.5 h-3.5" />
            {node.upvotes_count}
          </button>

          {user && (
            <button
              type="button"
              onClick={() => setReplyOpen((v) => !v)}
              className="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-1.5 rounded-lg text-[#5C5349] hover:bg-[#E8DEC9]/60 cursor-pointer"
            >
              <CornerDownRight className="w-3.5 h-3.5" />
              Reply
            </button>
          )}
        </div>

        {replyOpen && (
          <form onSubmit={submitReply} className="mt-3 flex flex-col sm:flex-row gap-2">
            <input
              value={replyText}
              onChange={(e) => setReplyText(e.target.value)}
              placeholder={`Reply to ${node.author.display_name}…`}
              className="tibeb-input !min-h-[42px]"
            />
            <button disabled={submitting} className="btn-ink !min-h-[42px] shrink-0">
              <Send className="w-3.5 h-3.5" />
              Reply
            </button>
          </form>
        )}
      </div>

      {node.replies?.map((child) => (
        <CommentItem key={child.id} node={child} onReply={onReply} onUpvote={onUpvote} />
      ))}
    </div>
  );
}

export function CommentTree({
  comments,
  postEndpoint,
  onChanged,
  placeholder = "Add a thoughtful reply…",
}: {
  comments: CommentNodeDTO[];
  postEndpoint: string;
  onChanged: () => void;
  placeholder?: string;
}) {
  const { user } = useAuth();
  const [body, setBody] = useState("");
  const [posting, setPosting] = useState(false);

  const postComment = async (text: string, parentId?: string) => {
    await apiFetch(postEndpoint, {
      method: "POST",
      body: JSON.stringify({ body: text, parent_id: parentId || null }),
    });
    onChanged();
  };

  const handleRootSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!body.trim()) return;
    setPosting(true);
    try {
      await postComment(body.trim());
      setBody("");
    } finally {
      setPosting(false);
    }
  };

  const handleUpvote = async (commentId: string) => {
    if (!user) return;
    await apiFetch(`/comments/${commentId}/upvote`, { method: "POST" });
    onChanged();
  };

  return (
    <div>
      {user ? (
        <form onSubmit={handleRootSubmit} className="flex flex-col sm:flex-row gap-2.5 mb-5">
          <input
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder={placeholder}
            className="tibeb-input"
          />
          <button disabled={posting || !body.trim()} className="btn-ink shrink-0">
            <Send className="w-4 h-4" />
            Send
          </button>
        </form>
      ) : (
        <p className="text-sm text-[#5C5349] mb-4 bg-[#FBF8F1] border border-[#1E1914]/20 rounded-xl px-4 py-3">
          Sign in to reply or upvote in this discussion.
        </p>
      )}

      {comments.length === 0 ? (
        <div className="text-center py-8 text-sm text-[#5C5349] border border-dashed border-[#1E1914]/25 rounded-xl">
          <MessageSquare className="w-5 h-5 mx-auto mb-2 opacity-60" />
          No replies yet. Start the conversation.
        </div>
      ) : (
        comments.map((node) => (
          <CommentItem
            key={node.id}
            node={node}
            onReply={(pid, text) => postComment(text, pid)}
            onUpvote={handleUpvote}
          />
        ))
      )}
    </div>
  );
}
