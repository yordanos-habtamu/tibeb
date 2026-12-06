package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	RoleReader  = "reader"
	RoleWriter  = "writer"
	RoleCurator = "curator"
	RoleAdmin   = "admin"
)

type User struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Username            string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Email               string     `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash        *string    `gorm:"type:text" json:"-"`
	DisplayName         string     `gorm:"size:120;not null" json:"display_name"`
	Bio                 string     `gorm:"type:text;default:''" json:"bio"`
	AvatarURL           string     `gorm:"type:text;default:''" json:"avatar_url"`
	EmailVerifiedAt     *time.Time `json:"email_verified_at"`
	OnboardingCompleted bool       `gorm:"default:false;not null" json:"onboarding_completed"`
	IsSuspended         bool       `gorm:"default:false;not null" json:"is_suspended"`
	SuspendedReason     string     `gorm:"type:text;default:''" json:"suspended_reason"`
	DefaultTemplateID   *uuid.UUID `gorm:"type:uuid" json:"default_template_id"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

	Roles  []UserRole  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Topics []UserTopic `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type UserRole struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	Role      string    `gorm:"size:32;primaryKey" json:"role"`
	GrantedAt time.Time `gorm:"autoCreateTime" json:"granted_at"`
}

type OAuthAccount struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Provider       string    `gorm:"size:32;uniqueIndex:idx_oauth_provider_uid;not null" json:"provider"`
	ProviderUserID string    `gorm:"size:255;uniqueIndex:idx_oauth_provider_uid;not null" json:"provider_user_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (o *OAuthAccount) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

type Session struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID           uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	FamilyID         uuid.UUID  `gorm:"type:uuid;index;not null" json:"family_id"`
	RefreshTokenHash string     `gorm:"size:128;uniqueIndex;not null" json:"-"`
	UserAgent        string     `gorm:"size:512;default:''" json:"user_agent"`
	IPAddress        string     `gorm:"size:64;default:''" json:"ip_address"`
	ExpiresAt        time.Time  `gorm:"not null" json:"expires_at"`
	RevokedAt        *time.Time `json:"revoked_at"`
	LastActiveAt     time.Time  `gorm:"autoUpdateTime" json:"last_active_at"`
	CreatedAt        time.Time  `json:"created_at"`
}

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.FamilyID == uuid.Nil {
		s.FamilyID = uuid.New()
	}
	return nil
}

type VerificationToken struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	Purpose   string     `gorm:"size:32;index;not null" json:"purpose"` // "verify_email" | "reset_password"
	TokenHash string     `gorm:"size:128;index;not null" json:"-"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (v *VerificationToken) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

type Topic struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Slug        string    `gorm:"size:64;uniqueIndex;not null" json:"slug"`
	Name        string    `gorm:"size:80;not null" json:"name"`
	Description string    `gorm:"type:text;default:''" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (t *Topic) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type UserTopic struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	TopicID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"topic_id"`
	Topic     Topic     `gorm:"foreignKey:TopicID" json:"topic"`
	CreatedAt time.Time `json:"created_at"`
}

type Follow struct {
	FollowerID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"follower_id"`
	FollowingID uuid.UUID `gorm:"type:uuid;primaryKey" json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Article struct {
	ID                uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	AuthorID          uuid.UUID      `gorm:"type:uuid;index;not null" json:"author_id"`
	Author            User           `gorm:"foreignKey:AuthorID" json:"author"`
	Slug              string         `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	Title             string         `gorm:"size:280;not null" json:"title"`
	Subtitle          string         `gorm:"size:400;default:''" json:"subtitle"`
	Category          string         `gorm:"size:64;default:'ESSAY'" json:"category"`
	CoverImageURL     string         `gorm:"type:text;default:''" json:"cover_image_url"`
	ContentJSON       datatypes.JSON `gorm:"type:jsonb;not null" json:"content_json"`
	ContentHTML       string         `gorm:"type:text;default:''" json:"content_html"`
	Excerpt           string         `gorm:"type:text;default:''" json:"excerpt"`
	ReadingTimeMins   int            `gorm:"default:1;not null" json:"reading_time_mins"`
	Status            string         `gorm:"size:24;index;default:'draft';not null" json:"status"` // draft | scheduled | published | archived
	Audience          string         `gorm:"size:24;default:'free';not null" json:"audience"`      // free | paid | circle
	IsFeatured        bool           `gorm:"index;default:false;not null" json:"is_featured"`      // Medium-style Staff Pick / Boost
	FeaturedAt        *time.Time     `json:"featured_at"`
	DefaultTemplateID *uuid.UUID     `gorm:"type:uuid" json:"default_template_id"`
	CircleID          *uuid.UUID     `gorm:"type:uuid;index" json:"circle_id"`
	ReactionsCount    int            `gorm:"default:0;not null" json:"reactions_count"`
	PDFDownloadsCount int            `gorm:"default:0;not null" json:"pdf_downloads_count"`
	ViewsCount        int            `gorm:"default:0;not null" json:"views_count"`
	ScheduledAt       *time.Time     `gorm:"index" json:"scheduled_at"`
	PublishedAt       *time.Time     `gorm:"index" json:"published_at"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`

	Topics []Topic `gorm:"many2many:article_topics;" json:"topics"`
}

func (a *Article) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

type Highlight struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	ArticleID    uuid.UUID `gorm:"type:uuid;index;not null" json:"article_id"`
	SelectedText string    `gorm:"type:text;not null" json:"selected_text"`
	Note         string    `gorm:"type:text;default:''" json:"note"`
	Color        string    `gorm:"size:24;default:'clay'" json:"color"`
	IsPublic     bool      `gorm:"default:false;not null" json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
}

func (h *Highlight) BeforeCreate(tx *gorm.DB) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	return nil
}

type Bookmark struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	ArticleID uuid.UUID `gorm:"type:uuid;primaryKey" json:"article_id"`
	Article   Article   `gorm:"foreignKey:ArticleID" json:"article"`
	CreatedAt time.Time `json:"created_at"`
}

type Reaction struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	ArticleID uuid.UUID `gorm:"type:uuid;primaryKey" json:"article_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Circles group community channels (like Hanna's Table -> #welcome, #discussion, #writing-prompts)
type Circle struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Slug         string    `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	Name         string    `gorm:"size:120;not null" json:"name"`
	Initials     string    `gorm:"size:4;not null" json:"initials"`
	AccentColor  string    `gorm:"size:16;default:'#B55029'" json:"accent_color"`
	Description  string    `gorm:"type:text;default:''" json:"description"`
	TopicID      *uuid.UUID `gorm:"type:uuid;index" json:"topic_id"`
	CreatedBy    uuid.UUID `gorm:"type:uuid;index;not null" json:"created_by"`
	Creator      User      `gorm:"foreignKey:CreatedBy" json:"creator"`
	MembersCount int       `gorm:"default:1;not null" json:"members_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Channels []Channel `gorm:"foreignKey:CircleID;constraint:OnDelete:CASCADE" json:"channels"`
}

func (c *Circle) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type CircleMember struct {
	CircleID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"circle_id"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CircleRole  string    `gorm:"size:24;default:'member';not null" json:"circle_role"` // owner | moderator | member
	JoinedAt    time.Time `gorm:"autoCreateTime" json:"joined_at"`
}

type Channel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CircleID    uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_circle_channel_slug;not null" json:"circle_id"`
	Slug        string    `gorm:"size:80;uniqueIndex:idx_circle_channel_slug;not null" json:"slug"`
	Name        string    `gorm:"size:80;not null" json:"name"`
	Description string    `gorm:"type:text;default:''" json:"description"`
	Position    int       `gorm:"default:0;not null" json:"position"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ch *Channel) BeforeCreate(tx *gorm.DB) error {
	if ch.ID == uuid.Nil {
		ch.ID = uuid.New()
	}
	return nil
}

type DiscussionThread struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	ChannelID       uuid.UUID  `gorm:"type:uuid;index;not null" json:"channel_id"`
	AuthorID        uuid.UUID  `gorm:"type:uuid;index;not null" json:"author_id"`
	Author          User       `gorm:"foreignKey:AuthorID" json:"author"`
	LinkedArticleID *uuid.UUID `gorm:"type:uuid" json:"linked_article_id"`
	LinkedArticle   *Article   `gorm:"foreignKey:LinkedArticleID" json:"linked_article,omitempty"`
	Title           string     `gorm:"size:240;not null" json:"title"`
	Body            string     `gorm:"type:text;not null" json:"body"`
	IsPinned        bool       `gorm:"default:false;not null" json:"is_pinned"`
	IsLocked        bool       `gorm:"default:false;not null" json:"is_locked"`
	UpvotesCount    int        `gorm:"default:0;not null" json:"upvotes_count"`
	RepliesCount    int        `gorm:"default:0;not null" json:"replies_count"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (dt *DiscussionThread) BeforeCreate(tx *gorm.DB) error {
	if dt.ID == uuid.Nil {
		dt.ID = uuid.New()
	}
	return nil
}

type ThreadUpvote struct {
	UserID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	ThreadID uuid.UUID `gorm:"type:uuid;primaryKey" json:"thread_id"`
}

type Comment struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	AuthorID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"author_id"`
	Author       User       `gorm:"foreignKey:AuthorID" json:"author"`
	ArticleID    *uuid.UUID `gorm:"type:uuid;index" json:"article_id"`
	ThreadID     *uuid.UUID `gorm:"type:uuid;index" json:"thread_id"`
	ParentID     *uuid.UUID `gorm:"type:uuid;index" json:"parent_id"`
	Depth        int        `gorm:"default:0;not null" json:"depth"`
	Body         string     `gorm:"type:text;not null" json:"body"`
	UpvotesCount int        `gorm:"default:0;not null" json:"upvotes_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type CommentUpvote struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CommentID uuid.UUID `gorm:"type:uuid;primaryKey" json:"comment_id"`
}

type CuratedCollection struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CuratorID     uuid.UUID `gorm:"type:uuid;index;not null" json:"curator_id"`
	Curator       User      `gorm:"foreignKey:CuratorID" json:"curator"`
	Slug          string    `gorm:"size:140;uniqueIndex;not null" json:"slug"`
	Title         string    `gorm:"size:180;not null" json:"title"`
	Description   string    `gorm:"type:text;default:''" json:"description"`
	CoverImageURL string    `gorm:"type:text;default:''" json:"cover_image_url"`
	IsPublic      bool      `gorm:"default:true;not null" json:"is_public"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Items []CollectionItem `gorm:"foreignKey:CollectionID;constraint:OnDelete:CASCADE" json:"items"`
}

func (cc *CuratedCollection) BeforeCreate(tx *gorm.DB) error {
	if cc.ID == uuid.Nil {
		cc.ID = uuid.New()
	}
	return nil
}

type CollectionItem struct {
	CollectionID uuid.UUID `gorm:"type:uuid;primaryKey" json:"collection_id"`
	ArticleID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"article_id"`
	Article      Article   `gorm:"foreignKey:ArticleID" json:"article"`
	Position     int       `gorm:"default:0;not null" json:"position"`
	CuratorNote  string    `gorm:"type:text;default:''" json:"curator_note"`
	AddedAt      time.Time `gorm:"autoCreateTime" json:"added_at"`
}

type PDFTemplate struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	OwnerID        *uuid.UUID     `gorm:"type:uuid;index" json:"owner_id"`
	Owner          *User          `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Name           string         `gorm:"size:120;not null" json:"name"`
	Slug           string         `gorm:"size:120;index;not null" json:"slug"`
	Description    string         `gorm:"type:text;default:''" json:"description"`
	IsSystemPreset bool           `gorm:"default:false;not null" json:"is_system_preset"`
	IsPublic       bool           `gorm:"default:false;not null" json:"is_public"`
	ConfigJSON     datatypes.JSON `gorm:"type:jsonb;not null" json:"config_json"`
	UsageCount     int            `gorm:"default:0;not null" json:"usage_count"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (pt *PDFTemplate) BeforeCreate(tx *gorm.DB) error {
	if pt.ID == uuid.Nil {
		pt.ID = uuid.New()
	}
	return nil
}

type NewsletterExport struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID           uuid.UUID      `gorm:"type:uuid;index;not null" json:"user_id"`
	TemplateID       *uuid.UUID     `gorm:"type:uuid" json:"template_id"`
	TemplateName     string         `gorm:"size:120;default:'Manuscript'" json:"template_name"`
	Title            string         `gorm:"size:240;not null" json:"title"`
	ArticleIDsJSON   datatypes.JSON `gorm:"type:jsonb;not null" json:"article_ids"`
	TemplateSnapshot datatypes.JSON `gorm:"type:jsonb;not null" json:"template_snapshot"`
	FileSizeBytes    int            `gorm:"default:0;not null" json:"file_size_bytes"`
	CreatedAt        time.Time      `json:"created_at"`
}

func (ne *NewsletterExport) BeforeCreate(tx *gorm.DB) error {
	if ne.ID == uuid.Nil {
		ne.ID = uuid.New()
	}
	return nil
}

// WriterSubscriptionPlan holds Substack-style publication pricing tiers for a writer.
type WriterSubscriptionPlan struct {
	WriterID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"writer_id"`
	Writer            User      `gorm:"foreignKey:WriterID;constraint:OnDelete:CASCADE" json:"-"`
	Enabled           bool      `gorm:"default:false;not null" json:"enabled"`
	Tagline           string    `gorm:"type:text;default:''" json:"tagline"`
	BenefitsText      string    `gorm:"type:text;default:''" json:"benefits_text"`
	MonthlyPriceCents int       `gorm:"default:500;not null" json:"monthly_price_cents"`
	AnnualPriceCents  int       `gorm:"default:5000;not null" json:"annual_price_cents"`
	FoundingPriceCents int      `gorm:"default:15000;not null" json:"founding_price_cents"`
	Currency          string    `gorm:"size:8;default:'USD';not null" json:"currency"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// WriterSubscription tracks a reader's free or paid subscription to a writer.
type WriterSubscription struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	WriterID         uuid.UUID  `gorm:"type:uuid;uniqueIndex:idx_writer_subscriber;not null" json:"writer_id"`
	Writer           User       `gorm:"foreignKey:WriterID" json:"-"`
	SubscriberID     uuid.UUID  `gorm:"type:uuid;uniqueIndex:idx_writer_subscriber;not null" json:"subscriber_id"`
	Subscriber       User       `gorm:"foreignKey:SubscriberID" json:"-"`
	Tier             string     `gorm:"size:24;default:'free';not null" json:"tier"`   // free | monthly | annual | founding
	Status           string     `gorm:"size:24;default:'active';not null" json:"status"` // active | canceled
	PriceCents       int        `gorm:"default:0;not null" json:"price_cents"`
	SourceArticleID  *uuid.UUID `gorm:"type:uuid;index" json:"source_article_id"`
	SourceArticle    *Article   `gorm:"foreignKey:SourceArticleID" json:"-"`
	StartedAt        time.Time  `json:"started_at"`
	CurrentPeriodEnd *time.Time `json:"current_period_end"`
	CanceledAt       *time.Time `json:"canceled_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (ws *WriterSubscription) BeforeCreate(tx *gorm.DB) error {
	if ws.ID == uuid.Nil {
		ws.ID = uuid.New()
	}
	if ws.StartedAt.IsZero() {
		ws.StartedAt = time.Now()
	}
	return nil
}

// SubscriptionTransaction logs each paid subscription payment with dynamic platform fee split.
type SubscriptionTransaction struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	SubscriptionID   uuid.UUID  `gorm:"type:uuid;index;not null" json:"subscription_id"`
	CheckoutID       *uuid.UUID `gorm:"type:uuid;index" json:"checkout_id,omitempty"`
	WriterID         uuid.UUID  `gorm:"type:uuid;index;not null" json:"writer_id"`
	Writer           User       `gorm:"foreignKey:WriterID" json:"-"`
	SubscriberID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"subscriber_id"`
	Subscriber       User       `gorm:"foreignKey:SubscriberID" json:"-"`
	ArticleID        *uuid.UUID `gorm:"type:uuid;index" json:"article_id"`
	Article          *Article   `gorm:"foreignKey:ArticleID" json:"-"`
	Tier             string     `gorm:"size:24;not null" json:"tier"` // monthly | annual | founding
	GatewayCode      string     `gorm:"size:64;default:'sandbox';not null" json:"gateway_code"`
	GatewayName      string     `gorm:"size:120;default:'Sandbox Demo';not null" json:"gateway_name"`
	ProviderRef      string     `gorm:"size:160;default:''" json:"provider_ref"`
	Currency         string     `gorm:"size:8;default:'USD';not null" json:"currency"`
	SplitMode        string     `gorm:"size:24;default:'platform_collect';not null" json:"split_mode"` // native_split | platform_collect
	GrossCents       int        `gorm:"not null" json:"gross_cents"`
	PlatformFeeCents int        `gorm:"not null" json:"platform_fee_cents"`
	WriterNetCents   int        `gorm:"not null" json:"writer_net_cents"`
	Status           string     `gorm:"size:24;default:'succeeded';not null" json:"status"` // succeeded | refunded
	ClearedAt        *time.Time `json:"cleared_at"`
	CreatedAt        time.Time  `gorm:"index" json:"created_at"`
}

func (st *SubscriptionTransaction) BeforeCreate(tx *gorm.DB) error {
	if st.ID == uuid.Nil {
		st.ID = uuid.New()
	}
	return nil
}

// WriterPayout tracks automatic and manual settlements paid out to writers.
type WriterPayout struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	WriterID           uuid.UUID  `gorm:"type:uuid;index;not null" json:"writer_id"`
	Writer             User       `gorm:"foreignKey:WriterID" json:"-"`
	AmountCents        int        `gorm:"not null" json:"amount_cents"`
	Currency           string     `gorm:"size:8;default:'USD';not null" json:"currency"`
	Mode               string     `gorm:"size:24;default:'automatic';not null" json:"mode"` // automatic | manual
	GatewayCode        string     `gorm:"size:64;default:'sandbox';not null" json:"gateway_code"`
	DestinationSummary string     `gorm:"size:200;default:''" json:"destination_summary"`
	ProviderTransferID string     `gorm:"size:160;default:''" json:"provider_transfer_id"`
	Status             string     `gorm:"size:24;default:'paid';not null" json:"status"` // paid | processing | failed | scheduled
	FailureReason      string     `gorm:"type:text;default:''" json:"failure_reason"`
	Attempts           int        `gorm:"default:1;not null" json:"attempts"`
	PeriodLabel        string     `gorm:"size:80;default:''" json:"period_label"`
	PaidAt             *time.Time `json:"paid_at"`
	CreatedAt          time.Time  `json:"created_at"`
}

func (wp *WriterPayout) BeforeCreate(tx *gorm.DB) error {
	if wp.ID == uuid.Nil {
		wp.ID = uuid.New()
	}
	return nil
}

// PlatformPaymentSettings is a singleton table controlled by Admin for platform fees, currencies, auto-payouts & treasury.
type PlatformPaymentSettings struct {
	ID                      uint           `gorm:"primaryKey" json:"id"`
	PlatformFeeBps          int            `gorm:"default:1000;not null" json:"platform_fee_bps"` // 1000 = 10.0%
	FlatFeeCents            int            `gorm:"default:0;not null" json:"flat_fee_cents"`
	DefaultCurrency         string         `gorm:"size:8;default:'USD';not null" json:"default_currency"`
	ExchangeRatesJSON       datatypes.JSON `gorm:"type:jsonb;not null" json:"exchange_rates"`
	AutoPayoutEnabled       bool           `gorm:"default:true;not null" json:"auto_payout_enabled"`
	PayoutCadence           string         `gorm:"size:24;default:'instant';not null" json:"payout_cadence"` // instant | daily | weekly | monthly
	PayoutHoldDays          int            `gorm:"default:0;not null" json:"payout_hold_days"`
	MinPayoutCents          int            `gorm:"default:500;not null" json:"min_payout_cents"`
	PlatformTreasuryName    string         `gorm:"size:120;default:'Tibeb Main Treasury'" json:"platform_treasury_name"`
	PlatformTreasuryMethod  string         `gorm:"size:48;default:'bank_settlement'" json:"platform_treasury_method"`
	PlatformTreasuryAccount string         `gorm:"size:200;default:'CBE / Merchant Settlement ••••4820'" json:"platform_treasury_account"`
	AutoSweepPlatformFees   bool           `gorm:"default:true;not null" json:"auto_sweep_platform_fees"`
	PaywallHeadline         string         `gorm:"size:240;default:''" json:"paywall_headline"`
	PaywallFooterNote       string         `gorm:"size:300;default:''" json:"paywall_footer_note"`
	AllowFreeTier           bool           `gorm:"default:true;not null" json:"allow_free_tier"`
	AllowFoundingTier       bool           `gorm:"default:true;not null" json:"allow_founding_tier"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

// PaymentGateway stores each Admin-maintained payment provider and its AES-256-GCM encrypted API keys.
type PaymentGateway struct {
	ID                      uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Code                    string         `gorm:"size:64;uniqueIndex;not null" json:"code"`
	ProviderType            string         `gorm:"size:32;index;not null" json:"provider_type"` // stripe | chapa | paypal | flutterwave | paystack | manual_bank | custom_http | sandbox
	DisplayName             string         `gorm:"size:120;not null" json:"display_name"`
	Description             string         `gorm:"type:text;default:''" json:"description"`
	BadgeText               string         `gorm:"size:64;default:''" json:"badge_text"`
	AccentColor             string         `gorm:"size:16;default:'#252E5B'" json:"accent_color"`
	LogoURL                 string         `gorm:"type:text;default:''" json:"logo_url"`
	Enabled                 bool           `gorm:"default:false;not null" json:"enabled"`
	Mode                    string         `gorm:"size:16;default:'test';not null" json:"mode"` // test | live
	SortOrder               int            `gorm:"default:10;not null" json:"sort_order"`
	SupportsCheckout        bool           `gorm:"default:true;not null" json:"supports_checkout"`
	SupportsPayouts         bool           `gorm:"default:false;not null" json:"supports_payouts"`
	SupportsNativeSplit     bool           `gorm:"default:false;not null" json:"supports_native_split"`
	SupportedCurrenciesJSON datatypes.JSON `gorm:"type:jsonb;not null" json:"supported_currencies"`
	PublicConfigJSON        datatypes.JSON `gorm:"type:jsonb;not null" json:"public_config"`
	EncryptedSecrets        string         `gorm:"type:text;default:''" json:"-"`
	LastTestedAt            *time.Time     `json:"last_tested_at"`
	LastTestStatus          string         `gorm:"size:240;default:''" json:"last_test_status"`
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

func (pg *PaymentGateway) BeforeCreate(tx *gorm.DB) error {
	if pg.ID == uuid.Nil {
		pg.ID = uuid.New()
	}
	return nil
}

// WriterPayoutAccount stores each writer's connected account / bank / mobile wallet for automatic payouts.
type WriterPayoutAccount struct {
	WriterID                uuid.UUID `gorm:"type:uuid;primaryKey" json:"writer_id"`
	Writer                  User      `gorm:"foreignKey:WriterID;constraint:OnDelete:CASCADE" json:"-"`
	PayoutMethod            string    `gorm:"size:32;default:'sandbox';not null" json:"payout_method"` // stripe_connect | chapa_bank | telebirr | paypal | flutterwave_bank | paystack_bank | bank_wire | sandbox
	ProviderAccountID       string    `gorm:"size:160;default:''" json:"provider_account_id"`
	BankCode                string    `gorm:"size:64;default:''" json:"bank_code"`
	BankName                string    `gorm:"size:120;default:''" json:"bank_name"`
	AccountHolderName       string    `gorm:"size:140;default:''" json:"account_holder_name"`
	AccountNumberMasked     string    `gorm:"size:64;default:''" json:"account_number_masked"`
	EncryptedAccountDetails string    `gorm:"type:text;default:''" json:"-"`
	Currency                string    `gorm:"size:8;default:'USD';not null" json:"currency"`
	AutoPayoutEnabled       bool      `gorm:"default:true;not null" json:"auto_payout_enabled"`
	Verified                bool      `gorm:"default:true;not null" json:"verified"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// PaymentCheckout tracks every payment attempt from creation through provider webhook/callback or manual review.
type PaymentCheckout struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Reference        string     `gorm:"size:80;uniqueIndex;not null" json:"reference"`
	GatewayID        *uuid.UUID `gorm:"type:uuid;index" json:"gateway_id"`
	GatewayCode      string     `gorm:"size:64;index;not null" json:"gateway_code"`
	GatewayName      string     `gorm:"size:120;not null" json:"gateway_name"`
	ProviderType     string     `gorm:"size:32;not null" json:"provider_type"`
	WriterID         uuid.UUID  `gorm:"type:uuid;index;not null" json:"writer_id"`
	Writer           User       `gorm:"foreignKey:WriterID" json:"-"`
	SubscriberID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"subscriber_id"`
	Subscriber       User       `gorm:"foreignKey:SubscriberID" json:"-"`
	SourceArticleID  *uuid.UUID `gorm:"type:uuid" json:"source_article_id"`
	Tier             string     `gorm:"size:24;not null" json:"tier"`
	Currency         string     `gorm:"size:8;default:'USD';not null" json:"currency"`
	AmountMinor      int        `gorm:"not null" json:"amount_minor"`
	AmountUSDCents   int        `gorm:"not null" json:"amount_usd_cents"`
	PlatformFeeBps   int        `gorm:"not null" json:"platform_fee_bps"`
	FlatFeeCents     int        `gorm:"default:0;not null" json:"flat_fee_cents"`
	SplitMode        string     `gorm:"size:24;default:'platform_collect';not null" json:"split_mode"`
	Status           string     `gorm:"size:24;index;default:'pending';not null" json:"status"` // pending | pending_review | succeeded | failed | canceled | refunded
	ProviderRef      string     `gorm:"size:160;default:''" json:"provider_ref"`
	CheckoutURL      string     `gorm:"type:text;default:''" json:"checkout_url"`
	ManualReference  string     `gorm:"size:160;default:''" json:"manual_reference"`
	ManualReceiptURL string     `gorm:"type:text;default:''" json:"manual_receipt_url"`
	ReviewNote       string     `gorm:"type:text;default:''" json:"review_note"`
	ReviewedBy       *uuid.UUID `gorm:"type:uuid" json:"reviewed_by"`
	CompletedAt      *time.Time `json:"completed_at"`
	CreatedAt        time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (pc *PaymentCheckout) BeforeCreate(tx *gorm.DB) error {
	if pc.ID == uuid.Nil {
		pc.ID = uuid.New()
	}
	return nil
}

// PlatformSettlement records platform fee payouts received into OUR platform treasury account.
type PlatformSettlement struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	GatewayCode        string     `gorm:"size:64;not null" json:"gateway_code"`
	AmountCents        int        `gorm:"not null" json:"amount_cents"`
	Currency           string     `gorm:"size:8;default:'USD';not null" json:"currency"`
	SettlementType     string     `gorm:"size:32;default:'auto_sweep';not null" json:"settlement_type"` // native_split | auto_sweep | manual_sweep
	DestinationLabel   string     `gorm:"size:200;default:''" json:"destination_label"`
	ProviderTransferID string     `gorm:"size:160;default:''" json:"provider_transfer_id"`
	Status             string     `gorm:"size:24;default:'settled';not null" json:"status"` // settled | pending
	PeriodLabel        string     `gorm:"size:80;default:''" json:"period_label"`
	SettledAt          *time.Time `json:"settled_at"`
	CreatedAt          time.Time  `gorm:"index" json:"created_at"`
}

func (ps *PlatformSettlement) BeforeCreate(tx *gorm.DB) error {
	if ps.ID == uuid.Nil {
		ps.ID = uuid.New()
	}
	return nil
}

// PaymentWebhookEvent logs incoming provider webhooks for security auditing and debugging.
type PaymentWebhookEvent struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	GatewayCode    string         `gorm:"size:64;index;not null" json:"gateway_code"`
	EventType      string         `gorm:"size:80;default:''" json:"event_type"`
	ProviderRef    string         `gorm:"size:160;default:''" json:"provider_ref"`
	SignatureValid bool           `gorm:"default:false;not null" json:"signature_valid"`
	Status         string         `gorm:"size:32;default:'received';not null" json:"status"` // processed | ignored | rejected | error
	ErrorMessage   string         `gorm:"type:text;default:''" json:"error_message"`
	PayloadJSON    datatypes.JSON `gorm:"type:jsonb" json:"payload_json"`
	ReceivedAt     time.Time      `gorm:"index" json:"received_at"`
}

func (we *PaymentWebhookEvent) BeforeCreate(tx *gorm.DB) error {
	if we.ID == uuid.Nil {
		we.ID = uuid.New()
	}
	if we.ReceivedAt.IsZero() {
		we.ReceivedAt = time.Now()
	}
	return nil
}

// AdminAuditLog records privileged admin actions for platform accountability.
type AdminAuditLog struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	AdminID     uuid.UUID `gorm:"type:uuid;index;not null" json:"admin_id"`
	Admin       User      `gorm:"foreignKey:AdminID" json:"-"`
	Action      string    `gorm:"size:80;index;not null" json:"action"`
	TargetType  string    `gorm:"size:48;not null" json:"target_type"`
	TargetID    string    `gorm:"size:80;default:''" json:"target_id"`
	TargetLabel string    `gorm:"size:240;default:''" json:"target_label"`
	Details     string    `gorm:"type:text;default:''" json:"details"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
}

func (al *AdminAuditLog) BeforeCreate(tx *gorm.DB) error {
	if al.ID == uuid.Nil {
		al.ID = uuid.New()
	}
	return nil
}
