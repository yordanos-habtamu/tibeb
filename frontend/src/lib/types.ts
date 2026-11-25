export type RoleName = "reader" | "writer" | "curator" | "admin";

export interface UserDTO {
  id: string;
  username: string;
  email?: string;
  display_name: string;
  bio: string;
  avatar_url: string;
  roles: RoleName[];
  is_admin: boolean;
  email_verified: boolean;
  onboarding_completed: boolean;
  default_template_id?: string | null;
  created_at: string;
}

export interface Topic {
  id: string;
  slug: string;
  name: string;
  description: string;
}

export interface ArticleCardDTO {
  id: string;
  slug: string;
  title: string;
  subtitle: string;
  category: string;
  cover_image_url: string;
  excerpt: string;
  reading_time_mins: number;
  status: "draft" | "scheduled" | "published" | "archived";
  audience: "free" | "circle";
  default_template_id?: string | null;
  circle_id?: string | null;
  reactions_count: number;
  pdf_downloads_count: number;
  views_count: number;
  scheduled_at?: string | null;
  published_at?: string | null;
  created_at: string;
  author: UserDTO;
  topics: Topic[];
  is_bookmarked: boolean;
  is_reacted: boolean;
  content_json?: Record<string, unknown>;
  content_html?: string;
}

export interface Highlight {
  id: string;
  user_id: string;
  article_id: string;
  selected_text: string;
  note: string;
  color: string;
  is_public: boolean;
  created_at: string;
}

export interface Channel {
  id: string;
  circle_id: string;
  slug: string;
  name: string;
  description: string;
  position: number;
}

export interface CircleDTO {
  id: string;
  slug: string;
  name: string;
  initials: string;
  accent_color: string;
  description: string;
  members_count: number;
  creator?: UserDTO;
  channels: Channel[];
  is_member: boolean;
}

export interface DiscussionThreadDTO {
  id: string;
  channel_id: string;
  title: string;
  body: string;
  is_pinned: boolean;
  is_locked?: boolean;
  upvotes_count: number;
  replies_count: number;
  created_at: string;
  author: UserDTO;
  is_upvoted: boolean;
  linked_article?: {
    id: string;
    slug: string;
    title: string;
  };
}

export interface CommentNodeDTO {
  id: string;
  parent_id?: string | null;
  depth: number;
  body: string;
  upvotes_count: number;
  is_upvoted: boolean;
  created_at: string;
  author: UserDTO;
  replies: CommentNodeDTO[];
}

export interface PDFTemplateConfig {
  heading_font: "Fraunces" | "EditorialSerif" | "CleanSans" | "ClassicSerif";
  body_font: "EditorialSerif" | "CleanSans" | "ClassicSerif";
  body_size: number;
  line_height: number;
  accent_color: string;
  background_color: string;
  ink_color: string;
  page_size: "A4" | "Letter" | "A5";
  columns: 1 | 2;
  margin_mm: number;
  cover_page: boolean;
  tibeb_border_band: boolean;
  page_numbers: boolean;
  qr_link: boolean;
  include_images: boolean;
  include_highlights: boolean;
  include_toc: boolean;
  masthead_title: string;
  footer_label: string;
}

export interface PDFTemplateDTO {
  id: string;
  owner_id?: string | null;
  name: string;
  slug: string;
  description: string;
  is_system_preset: boolean;
  is_public: boolean;
  config_json: PDFTemplateConfig;
  usage_count: number;
  created_at: string;
}

export interface NewsletterExportDTO {
  id: string;
  template_id?: string | null;
  template_name: string;
  title: string;
  article_ids: string[];
  file_size_bytes: number;
  created_at: string;
}

export interface CuratedCollectionDTO {
  id: string;
  slug: string;
  title: string;
  description: string;
  is_public: boolean;
  created_at: string;
  curator: UserDTO;
  items: {
    article_id: string;
    position: number;
    curator_note: string;
    article: {
      id: string;
      slug: string;
      title: string;
      excerpt: string;
      category: string;
      reading_time_mins: number;
      author: UserDTO;
    };
  }[];
}

export interface SessionDTO {
  id: string;
  user_agent: string;
  ip_address: string;
  last_active_at: string;
  created_at: string;
}
