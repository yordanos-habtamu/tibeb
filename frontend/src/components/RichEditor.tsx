"use client";

import React, { useRef, useState } from "react";
import { useEditor, EditorContent } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Image from "@tiptap/extension-image";
import LinkExt from "@tiptap/extension-link";
import Placeholder from "@tiptap/extension-placeholder";
import {
  Bold,
  Code,
  Heading2,
  ImagePlus,
  Italic,
  List,
  Loader2,
  Quote,
} from "lucide-react";
import { uploadImageFile } from "@/lib/api";

export function RichEditor({
  initialContent,
  onChange,
}: {
  initialContent?: Record<string, unknown>;
  onChange: (json: Record<string, unknown>, html: string) => void;
}) {
  const fileRef = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);

  const editor = useEditor({
    immediatelyRender: false,
    extensions: [
      StarterKit.configure({
        heading: { levels: [2, 3] },
      }),
      Image.configure({
        HTMLAttributes: { class: "rounded-xl my-4 border border-[#1E1914]/15" },
      }),
      LinkExt.configure({ openOnClick: false }),
      Placeholder.configure({ placeholder: "Start writing…" }),
    ],
    content: initialContent || {
      type: "doc",
      content: [{ type: "paragraph" }],
    },
    editorProps: {
      attributes: {
        class: "tibeb-prose min-h-[380px] focus:outline-none",
      },
    },
    onUpdate({ editor: ed }) {
      onChange(ed.getJSON() as Record<string, unknown>, ed.getHTML());
    },
  });

  const handleImagePick = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file || !editor) return;
    setUploading(true);
    try {
      const url = await uploadImageFile(file);
      editor.chain().focus().setImage({ src: url, alt: file.name }).run();
    } catch (err) {
      alert(err instanceof Error ? err.message : "Image upload failed");
    } finally {
      setUploading(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  };

  if (!editor) return null;

  const tools = [
    {
      label: "B",
      icon: Bold,
      active: editor.isActive("bold"),
      action: () => editor.chain().focus().toggleBold().run(),
    },
    {
      label: "I",
      icon: Italic,
      active: editor.isActive("italic"),
      action: () => editor.chain().focus().toggleItalic().run(),
    },
    {
      label: "Heading",
      icon: Heading2,
      active: editor.isActive("heading", { level: 2 }),
      action: () => editor.chain().focus().toggleHeading({ level: 2 }).run(),
    },
    {
      label: "Quote",
      icon: Quote,
      active: editor.isActive("blockquote"),
      action: () => editor.chain().focus().toggleBlockquote().run(),
    },
    {
      label: "Code",
      icon: Code,
      active: editor.isActive("codeBlock"),
      action: () => editor.chain().focus().toggleCodeBlock().run(),
    },
    {
      label: "List",
      icon: List,
      active: editor.isActive("bulletList"),
      action: () => editor.chain().focus().toggleBulletList().run(),
    },
  ];

  const renderToolbar = (mobile = false) => (
    <div className={`flex items-center gap-2 ${mobile ? "overflow-x-auto py-2 px-3" : "flex-wrap mb-6"}`}>
      {tools.map((t) => {
        const Icon = t.icon;
        return (
          <button
            key={t.label}
            type="button"
            onClick={t.action}
            className={`min-h-[42px] px-3.5 rounded-xl border text-sm font-semibold inline-flex items-center gap-1.5 shrink-0 transition cursor-pointer ${
              t.active
                ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45 hover:border-[#1E1914]"
            }`}
          >
            <Icon className="w-4 h-4" />
            <span>{t.label}</span>
          </button>
        );
      })}
      <button
        type="button"
        onClick={() => fileRef.current?.click()}
        disabled={uploading}
        className="min-h-[42px] px-3.5 rounded-xl border border-[#1E1914]/45 bg-[#FBF8F1] text-[#1E1914] hover:border-[#B55029] text-sm font-semibold inline-flex items-center gap-1.5 shrink-0 cursor-pointer"
      >
        {uploading ? <Loader2 className="w-4 h-4 animate-spin" /> : <ImagePlus className="w-4 h-4 text-[#B55029]" />}
        <span>Image</span>
      </button>
      <input
        ref={fileRef}
        type="file"
        accept="image/jpeg,image/png,image/webp,image/gif"
        className="hidden"
        onChange={handleImagePick}
      />
    </div>
  );

  return (
    <div>
      {/* Desktop inline toolbar (Page 9) */}
      <div className="hidden md:block">{renderToolbar(false)}</div>

      <EditorContent editor={editor} />

      {/* Mobile sticky bottom formatting bar (Page 12) */}
      <div className="md:hidden fixed bottom-0 inset-x-0 z-40 bg-[#FBF8F1]/96 backdrop-blur-md border-t border-[#1E1914]/25 safe-bottom">
        {renderToolbar(true)}
      </div>
    </div>
  );
}
