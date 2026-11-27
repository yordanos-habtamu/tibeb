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
  is_suspended?: boolean;
  suspended_reason?: string;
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
  audience: "free" | "paid" | "circle";
  is_featured?: boolean;
  featured_at?: string | null;
  is_paywalled?: boolean;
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

export type SubscriptionTier = "free" | "monthly" | "annual" | "founding";

export interface WriterSubscriptionPlanDTO {
  writer_id: string;
  enabled: boolean;
  tagline: string;
  benefits_text: string;
  monthly_price_cents: number;
  annual_price_cents: number;
  founding_price_cents: number;
  currency: string;
}

export interface WriterSubscriptionDTO {
  id: string;
  writer_id: string;
  subscriber_id: string;
  tier: SubscriptionTier;
  status: "active" | "canceled";
  price_cents: number;
  source_article_id?: string | null;
  started_at: string;
  current_period_end?: string | null;
  canceled_at?: string | null;
}

export interface WriterAnalyticsSeriesPoint {
  date: string;
  views: number;
  new_subs: number;
  paid_subs: number;
  revenue_cents: number;
  pdf_downloads: number;
}

export interface WriterPostAnalyticsRow {
  id: string;
  slug: string;
  title: string;
  category: string;
  status: "draft" | "scheduled" | "published" | "archived";
  audience: "free" | "paid" | "circle";
  is_featured: boolean;
  views_count: number;
  reactions_count: number;
  comments_count: number;
  pdf_downloads_count: number;
  engagement_rate: number;
  free_signups: number;
  paid_conversions: number;
  revenue_cents: number;
  published_at?: string | null;
  created_at: string;
}

export interface WriterSubscriberRow {
  id: string;
  user: UserDTO;
  tier: SubscriptionTier;
  status: "active" | "canceled";
  price_cents: number;
  ltv_cents: number;
  started_at: string;
  canceled_at?: string | null;
  source_article_title: string;
}

export interface WriterAnalyticsPayload {
  days: number;
  funnel: {
    total_subscribers: number;
    free_subscribers: number;
    paid_subscribers: number;
    founding_subscribers: number;
    canceled_subscribers: number;
    conversion_rate: number;
    mrr_cents: number;
    arr_cents: number;
    total_views: number;
    total_reactions: number;
    total_pdf_downloads: number;
    avg_engagement_rate: number;
  };
  series: WriterAnalyticsSeriesPoint[];
  posts: WriterPostAnalyticsRow[];
  subscribers: WriterSubscriberRow[];
}

export interface SubscriptionTransactionRow {
  id: string;
  writer?: UserDTO;
  subscriber: UserDTO;
  tier: string;
  gross_cents: number;
  platform_fee_cents: number;
  writer_net_cents: number;
  status: string;
  article_title: string;
  created_at: string;
}

export interface WriterPayoutDTO {
  id: string;
  writer_id: string;
  amount_cents: number;
  status: "paid" | "scheduled";
  period_label: string;
  paid_at?: string | null;
  created_at: string;
}

export interface WriterEarningsPayload {
  plan: WriterSubscriptionPlanDTO;
  summary: {
    arr_cents: number;
    mrr_cents: number;
    lifetime_gross_cents: number;
    lifetime_fee_cents: number;
    lifetime_net_cents: number;
    paid_out_cents: number;
    pending_payout_cents: number;
    paid_subscribers: number;
    free_subscribers: number;
    platform_fee_percent: number;
  };
  transactions: SubscriptionTransactionRow[];
  payouts: WriterPayoutDTO[];
}

export interface AdminWriterSummary {
  user: UserDTO;
  plan: WriterSubscriptionPlanDTO;
  total_posts: number;
  published_posts: number;
  paid_posts: number;
  total_views: number;
  total_reactions: number;
  total_pdf_downloads: number;
  followers_count: number;
  free_subscribers: number;
  paid_subscribers: number;
  founding_subs: number;
  conversion_rate: number;
  mrr_cents: number;
  arr_cents: number;
  lifetime_gross_cents: number;
  platform_fee_cents: number;
  lifetime_net_cents: number;
  paid_out_cents: number;
  pending_payout_cents: number;
}

export interface AdminOverviewPayload {
  days: number;
  kpis: {
    total_users: number;
    writers_count: number;
    curators_count: number;
    verified_users: number;
    suspended_users: number;
    onboarded_users: number;
    active_sessions: number;
    total_articles: number;
    published_articles: number;
    draft_articles: number;
    scheduled_articles: number;
    archived_articles: number;
    featured_articles: number;
    paid_articles: number;
    total_views: number;
    total_reactions: number;
    engagement_rate: number;
    total_pdf_downloads: number;
    total_exports: number;
    total_templates: number;
    custom_templates: number;
    circles_count: number;
    threads_count: number;
    comments_count: number;
    highlights_count: number;
    platform_arr_cents: number;
    platform_mrr_cents: number;
    gmv_cents: number;
    platform_fee_cents: number;
    writer_net_cents: number;
    pending_payouts_cents: number;
    active_free_subs: number;
    active_paid_subs: number;
    founding_subs: number;
    canceled_subs: number;
    paid_conversion_rate: number;
  };
  series: {
    date: string;
    revenue_cents: number;
    views: number;
    new_users: number;
    new_posts: number;
    paid_subs: number;
    pdf_downloads: number;
  }[];
  topics: {
    id: string;
    slug: string;
    name: string;
    articles_count: number;
    views_count: number;
    pdf_downloads_count: number;
    followers_count: number;
  }[];
  top_stories: {
    id: string;
    slug: string;
    title: string;
    category: string;
    audience: "free" | "paid" | "circle";
    is_featured: boolean;
    views_count: number;
    reactions_count: number;
    pdf_downloads_count: number;
    author: UserDTO;
    published_at?: string | null;
  }[];
  top_writers: AdminWriterSummary[];
}

export interface AdminArticleRow {
  id: string;
  slug: string;
  title: string;
  subtitle: string;
  category: string;
  status: "draft" | "scheduled" | "published" | "archived";
  audience: "free" | "paid" | "circle";
  is_featured: boolean;
  featured_at?: string | null;
  views_count: number;
  reactions_count: number;
  comments_count: number;
  pdf_downloads_count: number;
  paid_conversions: number;
  reading_time_mins: number;
  published_at?: string | null;
  created_at: string;
  author: UserDTO;
  topics: Topic[];
}

export interface AdminUserRow extends UserDTO {
  articles_count: number;
  total_views: number;
  followers_count: number;
  active_sessions: number;
  pdf_exports_count: number;
}

export interface AdminAuditLogRow {
  id: string;
  admin: UserDTO;
  action: string;
  target_type: string;
  target_id: string;
  target_label: string;
  details: string;
  created_at: string;
}
