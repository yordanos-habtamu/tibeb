package database

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/auth"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/pdf"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func seedDemoCatalog(db *gorm.DB, topicMap map[string]models.Topic, manuscriptTpl models.PDFTemplate) {
	now := time.Now()

	ensureUser := func(username, email, password, displayName, bio string, roles []string, topicSlugs []string, onboarded bool) models.User {
		var u models.User
		err := db.Where("username = ?", username).First(&u).Error
		if err != nil {
			hash, _ := auth.HashPassword(password)
			var verifiedAt *time.Time
			if onboarded {
				verifiedAt = &now
			}
			u = models.User{
				Username:            username,
				Email:               email,
				PasswordHash:        &hash,
				DisplayName:         displayName,
				Bio:                 bio,
				EmailVerifiedAt:     verifiedAt,
				OnboardingCompleted: onboarded,
				DefaultTemplateID:   &manuscriptTpl.ID,
			}
			if err := db.Create(&u).Error; err != nil {
				log.Printf("[seed] failed creating user %s: %v", username, err)
				return u
			}
		}
		for _, r := range roles {
			db.FirstOrCreate(&models.UserRole{UserID: u.ID, Role: r})
		}
		for _, slug := range topicSlugs {
			if tp, ok := topicMap[slug]; ok {
				db.FirstOrCreate(&models.UserTopic{UserID: u.ID, TopicID: tp.ID})
			}
		}
		return u
	}

	// 1. Seed Users covering every role combination & onboarding flow
	creed47 := ensureUser(
		"creed47", "creed47@tibeb.app", "TibebAdmin2026!",
		"Yordanos H.",
		"Founder & platform steward. Building thoughtful digital reading rooms and custom print presses.",
		[]string{models.RoleReader, models.RoleWriter, models.RoleCurator},
		[]string{"tech", "design", "essays", "culture"},
		true,
	)
	hanna := ensureUser(
		"hanna", "hanna@tibeb.app", "tibeb-demo-pass-2026",
		"Hanna B.",
		"Essays on craft, ritual, and slow work. Hosting Hanna's Table.",
		[]string{models.RoleReader, models.RoleWriter, models.RoleCurator},
		[]string{"essays", "culture", "food", "poetry"},
		true,
	)
	samuel := ensureUser(
		"samuel", "samuel@tibeb.app", "tibeb-demo-pass-2026",
		"Samuel T.",
		"Software architect & typographer writing on durable tools, Go systems, and bookmaking.",
		[]string{models.RoleReader, models.RoleWriter, models.RoleCurator},
		[]string{"tech", "design", "essays"},
		true,
	)
	lina := ensureUser(
		"lina", "lina@tibeb.app", "LinaWriter2026!",
		"Lina M.",
		"Fiction writer and poet collecting rainy-afternoon stories and quiet train dispatches.",
		[]string{models.RoleReader, models.RoleWriter},
		[]string{"fiction", "poetry", "culture"},
		true,
	)
	dawit := ensureUser(
		"dawit", "dawit@tibeb.app", "DawitCurator2026!",
		"Dawit K.",
		"Archivist & curator assembling themed weekend reading editions from across Tibeb.",
		[]string{models.RoleReader, models.RoleCurator},
		[]string{"history", "culture", "essays"},
		true,
	)
	mira := ensureUser(
		"mira", "mira@tibeb.app", "MiraReader2026!",
		"Mira A.",
		"Avid reader, tea drinker, and collector of custom zine PDFs.",
		[]string{models.RoleReader},
		[]string{"food", "essays", "fiction"},
		true,
	)
	_ = ensureUser(
		"newbie", "newbie@tibeb.app", "NewbieFlow2026!",
		"Selam N.",
		"Brand new reader ready to test the onboarding flow.",
		[]string{models.RoleReader},
		nil,
		false,
	)

	// 2. Seed Circles & Channels
	ensureCircle := func(slug, name, initials, accent, desc, topicSlug string, owner models.User, members []models.User, channelDefs [][2]string) (models.Circle, map[string]models.Channel) {
		var ci models.Circle
		if err := db.Where("slug = ?", slug).First(&ci).Error; err != nil {
			var tid *uuid.UUID
			if tp, ok := topicMap[topicSlug]; ok {
				id := tp.ID
				tid = &id
			}
			ci = models.Circle{
				Slug:         slug,
				Name:         name,
				Initials:     initials,
				AccentColor:  accent,
				Description:  desc,
				TopicID:      tid,
				CreatedBy:    owner.ID,
				MembersCount: len(members) + 1,
			}
			db.Create(&ci)
		}
		db.FirstOrCreate(&models.CircleMember{CircleID: ci.ID, UserID: owner.ID, CircleRole: "owner"})
		for _, m := range members {
			db.FirstOrCreate(&models.CircleMember{CircleID: ci.ID, UserID: m.ID, CircleRole: "member"})
		}
		chMap := map[string]models.Channel{}
		for pos, def := range channelDefs {
			var ch models.Channel
			if err := db.Where("circle_id = ? AND slug = ?", ci.ID, def[0]).First(&ch).Error; err != nil {
				ch = models.Channel{
					CircleID:    ci.ID,
					Slug:        def[0],
					Name:        def[0],
					Description: def[1],
					Position:    pos,
				}
				db.Create(&ch)
			}
			chMap[def[0]] = ch
		}
		return ci, chMap
	}

	hannasTable, htChannels := ensureCircle(
		"hannas-table", "Hanna's Table", "HT", "#B55029",
		"A circle for readers of slow writing. Weekly prompts, craft discussions, and print-ready editions.",
		"essays", hanna, []models.User{samuel, lina, mira, creed47},
		[][2]string{
			{"welcome", "Introduce yourself and what you're reading."},
			{"discussion", "Craft notes, editing questions, and essay threads."},
			{"writing-prompts", "Weekly slow-writing prompts and excerpts."},
		},
	)
	slowReaders, srChannels := ensureCircle(
		"slow-readers", "Slow Readers", "SR", "#252E5B",
		"Long-form engineering, design typography, and humane software discussions.",
		"tech", samuel, []models.User{hanna, creed47, dawit},
		[][2]string{
			{"discussion", "Systems, typography, and thoughtful craft."},
			{"print-templates", "Share and critique custom PDF print templates."},
		},
	)
	_, arChannels := ensureCircle(
		"archival-room", "The Archival Room", "AR", "#6D3354",
		"Curated weekend digests, oral histories, and fiction workshops.",
		"history", dawit, []models.User{hanna, lina, mira},
		[][2]string{
			{"welcome", "Share a book or archive you keep returning to."},
			{"weekend-editions", "Discuss bundled PDF editions and reading lists."},
		},
	)

	// 3. Seed Custom User-Created PDF Templates (beyond system presets)
	mustJSON := func(v interface{}) datatypes.JSON {
		b, _ := json.Marshal(v)
		return datatypes.JSON(b)
	}
	ensureCustomTemplate := func(slug, name, desc string, owner models.User, cfg pdf.TemplateConfig) models.PDFTemplate {
		var tpl models.PDFTemplate
		if err := db.Where("slug = ?", slug).First(&tpl).Error; err != nil {
			tpl = models.PDFTemplate{
				OwnerID:        &owner.ID,
				Name:           name,
				Slug:           slug,
				Description:    desc,
				IsSystemPreset: false,
				IsPublic:       true,
				ConfigJSON:     mustJSON(pdf.SanitizeConfig(cfg)),
				UsageCount:     12,
			}
			db.Create(&tpl)
		}
		return tpl
	}
	addisTwoColTpl := ensureCustomTemplate(
		"addis-two-column-plum", "Addis Two-Column",
		"Warm cream A4 two-column journal layout with plum accents and QR backlinks.",
		hanna,
		pdf.TemplateConfig{
			HeadingFont:       "Fraunces",
			BodyFont:          "EditorialSerif",
			BodySize:          10,
			LineHeight:        1.5,
			AccentColor:       "#6D3354",
			BackgroundColor:   "#FAF6EE",
			InkColor:          "#1E1914",
			PageSize:          "A4",
			Columns:           2,
			MarginMM:          18,
			CoverPage:         true,
			TibebBorderBand:   true,
			PageNumbers:       true,
			QRLink:            true,
			IncludeImages:     true,
			IncludeHighlights: true,
			IncludeTOC:        true,
			MastheadTitle:     "Tibeb · Journal",
			FooterLabel:       "Tibeb Journal",
		},
	)
	_ = ensureCustomTemplate(
		"indigo-pocket-zine", "Indigo Pocket Zine",
		"Compact A5 single-column booklet tuned for commuters and mobile readers.",
		samuel,
		pdf.TemplateConfig{
			HeadingFont:       "Fraunces",
			BodyFont:          "CleanSans",
			BodySize:          10,
			LineHeight:        1.48,
			AccentColor:       "#252E5B",
			BackgroundColor:   "#FFFFFF",
			InkColor:          "#1E1914",
			PageSize:          "A5",
			Columns:           1,
			MarginMM:          16,
			CoverPage:         true,
			TibebBorderBand:   true,
			PageNumbers:       true,
			QRLink:            true,
			IncludeImages:     true,
			IncludeHighlights: true,
			IncludeTOC:        true,
			MastheadTitle:     "Slow Readers Press",
			FooterLabel:       "Slow Readers",
		},
	)

	// 4. Seed Blogs / Articles (Published across all topics + Draft + Scheduled)
	docFromBlocks := func(blocks []map[string]interface{}) datatypes.JSON {
		return mustJSON(map[string]interface{}{"type": "doc", "content": blocks})
	}
	ensureArticle := func(a models.Article, topicSlugs []string) models.Article {
		var existing models.Article
		if err := db.Where("slug = ?", a.Slug).First(&existing).Error; err == nil {
			return existing
		}
		var topics []models.Topic
		for _, s := range topicSlugs {
			if tp, ok := topicMap[s]; ok {
				topics = append(topics, tp)
			}
		}
		a.Topics = topics
		db.Create(&a)
		return a
	}

	pubAgo := func(h int) *time.Time {
		t := now.Add(-time.Duration(h) * time.Hour)
		return &t
	}
	schedAhead := func(h int) *time.Time {
		t := now.Add(time.Duration(h) * time.Hour)
		return &t
	}

	art1 := ensureArticle(models.Article{
		AuthorID: hanna.ID,
		Slug:     "what-the-coffee-ceremony-taught-me-about-slow-writing",
		Title:    "What the coffee ceremony taught me about slow writing",
		Subtitle: "Three rounds, no shortcuts—and why treating a draft like hospitality changes every sentence.",
		Category: "ESSAY",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front of you, and nobody is allowed to hurry the jebena."}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "I started drafting the same way: one pass for the idea, one for the shape, one for the sound of every sentence aloud, and I stopped treating a blank page like an inbox that had to be cleared before noon."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "Abol: the first pour is for honesty"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "In the first round, the coffee is strongest and least polite. First drafts deserve the same permission. Write down what actually surprised you—the image that lingered on your walk home, the sentence someone said across the table that refused to leave."}}},
			{"type": "blockquote", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Read your draft aloud, then cut the first line. Almost every essay truly starts in the second paragraph."}}}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "Tona and Baraka: editing as hospitality"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "The second and third rounds soften the edges without losing the warmth. Good editing is not about sounding clever; it is hospitality for the reader. Clear transitions, breathing room between ideas, and a layout you would gladly hand someone printed on cream paper."}}},
		}),
		ContentHTML:       "<p>Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front of you, and nobody is allowed to hurry the jebena.</p><p>I started drafting the same way: one pass for the idea, one for the shape, one for the sound of every sentence aloud, and I stopped treating a blank page like an inbox that had to be cleared before noon.</p><h2>Abol: the first pour is for honesty</h2><p>In the first round, the coffee is strongest and least polite. First drafts deserve the same permission. Write down what actually surprised you—the image that lingered on your walk home, the sentence someone said across the table that refused to leave.</p><blockquote><p>Read your draft aloud, then cut the first line. Almost every essay truly starts in the second paragraph.</p></blockquote><h2>Tona and Baraka: editing as hospitality</h2><p>The second and third rounds soften the edges without losing the warmth. Good editing is not about sounding clever; it is hospitality for the reader. Clear transitions, breathing room between ideas, and a layout you would gladly hand someone printed on cream paper.</p>",
		Excerpt:           "Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front of you, and nobody is allowed to hurry the jebena.",
		ReadingTimeMins:   7,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &hannasTable.ID,
		ReactionsCount:    48,
		PDFDownloadsCount: 19,
		ViewsCount:        312,
		PublishedAt:       pubAgo(18),
	}, []string{"essays", "culture", "food"})

	art2 := ensureArticle(models.Article{
		AuthorID: samuel.ID,
		Slug:     "designing-digital-essays-that-feel-like-print",
		Title:    "Designing digital essays that feel like print",
		Subtitle: "How structured editors, pure-Go typesetting, and tactile typography bridge the web and paper.",
		Category: "DESIGN & TECH",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Most writing on the web evaporates inside an algorithmic timeline within twenty-four hours. Yet the essays we actually remember are the ones we print, underline, fold into a bag, or read offline on a Sunday morning."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "Why structured blocks beat fragile HTML"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "When an article is stored as a clean document tree rather than ad-hoc styles, the same piece can live beautifully on a phone screen, sync for offline reading in a PWA, and typeset itself into a crisp A4 Manuscript or A5 Zine PDF in milliseconds."}}},
			{"type": "codeBlock", "content": []map[string]interface{}{{"type": "text", "text": "// Pure-Go editorial typesetting without browser overhead\npdfBytes, err := renderer.Render(pdf.RenderRequest{\n    IssueTitle: \"Sunday Slow Reading\",\n    Config:     templateConfig,\n    Articles:   selectedArticles,\n})"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Give readers control over margins, typefaces, and bundled editions, and a blog quietly becomes a personal press."}}},
		}),
		ContentHTML:       "<p>Most writing on the web evaporates inside an algorithmic timeline within twenty-four hours. Yet the essays we actually remember are the ones we print, underline, fold into a bag, or read offline on a Sunday morning.</p><h2>Why structured blocks beat fragile HTML</h2><p>When an article is stored as a clean document tree rather than ad-hoc styles, the same piece can live beautifully on a phone screen, sync for offline reading in a PWA, and typeset itself into a crisp A4 Manuscript or A5 Zine PDF in milliseconds.</p><pre><code>// Pure-Go editorial typesetting without browser overhead\npdfBytes, err := renderer.Render(pdf.RenderRequest{\n    IssueTitle: \"Sunday Slow Reading\",\n    Config:     templateConfig,\n    Articles:   selectedArticles,\n})</code></pre><p>Give readers control over margins, typefaces, and bundled editions, and a blog quietly becomes a personal press.</p>",
		Excerpt:           "Most writing on the web evaporates inside an algorithmic timeline within twenty-four hours. Yet the essays we actually remember are the ones we print and keep.",
		ReadingTimeMins:   6,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &slowReaders.ID,
		ReactionsCount:    34,
		PDFDownloadsCount: 27,
		ViewsCount:        245,
		PublishedAt:       pubAgo(36),
	}, []string{"tech", "design", "essays"})

	art3 := ensureArticle(models.Article{
		AuthorID: hanna.ID,
		Slug:     "the-geometry-of-a-woven-border",
		Title:    "The geometry of a woven border",
		Subtitle: "What traditional Ethiopian weaving teaches us about durable craft, wisdom, and community.",
		Category: "CULTURE",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Look closely at the hem of a handwoven shemma and you will notice a quiet geometry: tiny repeating diamonds, clay against indigo against raw cotton. In Amharic, that woven border is called tibeb—the same word used for wisdom and craft."}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Craft is never decoration pasted on at the end. It is the structure that keeps the cloth from fraying. The same holds true for communities built around thoughtful writing: clear norms, generous margins, and spaces where conversation moves at human speed."}}},
		}),
		ContentHTML:       "<p>Look closely at the hem of a handwoven shemma and you will notice a quiet geometry: tiny repeating diamonds, clay against indigo against raw cotton. In Amharic, that woven border is called tibeb—the same word used for wisdom and craft.</p><p>Craft is never decoration pasted on at the end. It is the structure that keeps the cloth from fraying. The same holds true for communities built around thoughtful writing: clear norms, generous margins, and spaces where conversation moves at human speed.</p>",
		Excerpt:           "Look closely at the hem of a handwoven shemma and you will notice a quiet geometry: tiny repeating diamonds, clay against indigo against raw cotton.",
		ReadingTimeMins:   5,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &hannasTable.ID,
		ReactionsCount:    61,
		PDFDownloadsCount: 15,
		ViewsCount:        410,
		PublishedAt:       pubAgo(60),
	}, []string{"culture", "history", "poetry"})

	art4 := ensureArticle(models.Article{
		AuthorID: lina.ID,
		Slug:     "the-quiet-mechanics-of-an-afternoon-rain",
		Title:    "The quiet mechanics of an afternoon rain in Addis",
		Subtitle: "A short piece of fiction about tin roofs, cardamom tea, and a letter left half-folded.",
		Category: "FICTION",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "At four o'clock the corrugated iron above Bole Micael began its daily percussion—first three hesitant drops, then a steady silver curtain that turned the red earth dark as roasted coffee."}}},
			{"type": "blockquote", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Nothing important ever happens on time in July, Grandmother used to say, because the sky insists on finishing its sentence first."}}}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Marta tucked the unmailed notebook inside her coat and ordered a second glass of spiced tea, watching commuters shelter beneath blue awnings until the gutters sang."}}},
		}),
		ContentHTML:       "<p>At four o'clock the corrugated iron above Bole Micael began its daily percussion—first three hesitant drops, then a steady silver curtain that turned the red earth dark as roasted coffee.</p><blockquote><p>Nothing important ever happens on time in July, Grandmother used to say, because the sky insists on finishing its sentence first.</p></blockquote><p>Marta tucked the unmailed notebook inside her coat and ordered a second glass of spiced tea, watching commuters shelter beneath blue awnings until the gutters sang.</p>",
		Excerpt:           "At four o'clock the corrugated iron above Bole Micael began its daily percussion—first three hesitant drops, then a steady silver curtain.",
		ReadingTimeMins:   4,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &addisTwoColTpl.ID,
		CircleID:          &hannasTable.ID,
		ReactionsCount:    29,
		PDFDownloadsCount: 11,
		ViewsCount:        198,
		PublishedAt:       pubAgo(10),
	}, []string{"fiction", "culture"})

	art5 := ensureArticle(models.Article{
		AuthorID: samuel.ID,
		Slug:     "offline-first-pwas-for-unreliable-networks",
		Title:    "Offline-first PWAs for readers on the move",
		Subtitle: "Practical notes on service workers, cache-first reading rooms, and keeping long-form text available without signal.",
		Category: "TECH",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "If an essay requires three megabytes of tracking scripts and a constant cellular handshake just to scroll paragraph four, the web has forgotten what paper already solved."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "Three rules for resilient reading apps"}}},
			{"type": "bulletList", "content": []map[string]interface{}{
				{"type": "listItem", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Cache the app shell and saved essay documents locally so airplanes and tunnels never interrupt reading."}}}}},
				{"type": "listItem", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Keep interactive tap targets at least 44px tall so thumbs never miss on cramped buses."}}}}},
				{"type": "listItem", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Offer crisp PDF exports for readers who want a permanent, portable copy."}}}}},
			}},
		}),
		ContentHTML:       "<p>If an essay requires three megabytes of tracking scripts and a constant cellular handshake just to scroll paragraph four, the web has forgotten what paper already solved.</p><h2>Three rules for resilient reading apps</h2><ul><li>Cache the app shell and saved essay documents locally so airplanes and tunnels never interrupt reading.</li><li>Keep interactive tap targets at least 44px tall so thumbs never miss on cramped buses.</li><li>Offer crisp PDF exports for readers who want a permanent, portable copy.</li></ul>",
		Excerpt:           "If an essay requires three megabytes of tracking scripts and a constant cellular handshake just to scroll paragraph four, the web has forgotten what paper already solved.",
		ReadingTimeMins:   5,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &slowReaders.ID,
		ReactionsCount:    41,
		PDFDownloadsCount: 22,
		ViewsCount:        289,
		PublishedAt:       pubAgo(24),
	}, []string{"tech", "design"})

	art6 := ensureArticle(models.Article{
		AuthorID: hanna.ID,
		Slug:     "berbere-patience-and-the-spice-drawer-as-memory",
		Title:    "Berbere, patience, and the spice drawer as memory",
		Subtitle: "Why drying chilies on woven trays in October is an exercise in seasonal attention.",
		Category: "FOOD",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Every kitchen carries a quiet calendar. Before a single jar of berbere is ground, there is a week of sun-drying long red pods, toasting fenugreek and korarima, and arguing lovingly over the exact ratio of ginger to garlic."}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Nothing made well in a kitchen is rushed; it borrows time from sunshine and hands that remember what the scale cannot measure."}}},
		}),
		ContentHTML:       "<p>Every kitchen carries a quiet calendar. Before a single jar of berbere is ground, there is a week of sun-drying long red pods, toasting fenugreek and korarima, and arguing lovingly over the exact ratio of ginger to garlic.</p><p>Nothing made well in a kitchen is rushed; it borrows time from sunshine and hands that remember what the scale cannot measure.</p>",
		Excerpt:           "Every kitchen carries a quiet calendar. Before a single jar of berbere is ground, there is a week of sun-drying pods and toasting korarima.",
		ReadingTimeMins:   4,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &hannasTable.ID,
		ReactionsCount:    53,
		PDFDownloadsCount: 16,
		ViewsCount:        330,
		PublishedAt:       pubAgo(44),
	}, []string{"food", "culture", "essays"})

	_ = ensureArticle(models.Article{
		AuthorID: lina.ID,
		Slug:     "three-poems-on-morning-light",
		Title:    "Three poems on morning light",
		Subtitle: "Short verses written between six and seven before the city traffic wakes.",
		Category: "POETRY",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "I. Kettle"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Steam writes a brief cursive on the windowpane—an archive that vanishes the moment the sun clears the eucalyptus hill."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "II. Ink"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Blue-black dries darker by dusk, as though every margin note had time to think twice."}}},
		}),
		ContentHTML:       "<h2>I. Kettle</h2><p>Steam writes a brief cursive on the windowpane—an archive that vanishes the moment the sun clears the eucalyptus hill.</p><h2>II. Ink</h2><p>Blue-black dries darker by dusk, as though every margin note had time to think twice.</p>",
		Excerpt:           "Steam writes a brief cursive on the windowpane—an archive that vanishes the moment the sun clears the eucalyptus hill.",
		ReadingTimeMins:   3,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &addisTwoColTpl.ID,
		ReactionsCount:    27,
		PDFDownloadsCount: 9,
		ViewsCount:        164,
		PublishedAt:       pubAgo(14),
	}, []string{"poetry", "essays"})

	_ = ensureArticle(models.Article{
		AuthorID: creed47.ID,
		Slug:     "building-tibeb-go-postgres-and-pure-go-pdfs",
		Title:    "Building Tibeb: Go, PostgreSQL, and pure-Go PDF presses",
		Subtitle: "Why we skipped headless browsers and rendered magazine-grade newsletters directly from TipTap JSON.",
		Category: "TECH",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "When deploying a full-stack editorial platform on Render's lean containers and Vercel's edge network, every megabyte of RAM matters. Spinning up Chromium just to print an essay wastes hundreds of megabytes."}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Instead, Tibeb walks the writer's structured TipTap JSON blocks directly in Go using go-pdf/fpdf, applying each reader's validated custom print template in under fifty milliseconds."}}},
			{"type": "codeBlock", "content": []map[string]interface{}{{"type": "text", "text": "cfg := pdf.SanitizeConfig(userTemplate.ConfigJSON)\npdfBytes, err := renderer.Render(pdf.RenderRequest{Config: cfg, Articles: bundle})"}}},
		}),
		ContentHTML:       "<p>When deploying a full-stack editorial platform on Render's lean containers and Vercel's edge network, every megabyte of RAM matters. Spinning up Chromium just to print an essay wastes hundreds of megabytes.</p><p>Instead, Tibeb walks the writer's structured TipTap JSON blocks directly in Go using go-pdf/fpdf, applying each reader's validated custom print template in under fifty milliseconds.</p><pre><code>cfg := pdf.SanitizeConfig(userTemplate.ConfigJSON)\npdfBytes, err := renderer.Render(pdf.RenderRequest{Config: cfg, Articles: bundle})</code></pre>",
		Excerpt:           "Why we skipped headless browsers and rendered magazine-grade newsletters directly from TipTap JSON in Go.",
		ReadingTimeMins:   6,
		Status:            "published",
		Audience:          "free",
		DefaultTemplateID: &manuscriptTpl.ID,
		CircleID:          &slowReaders.ID,
		ReactionsCount:    39,
		PDFDownloadsCount: 14,
		ViewsCount:        210,
		PublishedAt:       pubAgo(6),
	}, []string{"tech", "design"})

	// Draft & Scheduled posts for Lina so Writer Studio shows all post lifecycle states
	_ = ensureArticle(models.Article{
		AuthorID: lina.ID,
		Slug:     "the-station-at-midnight-draft",
		Title:    "The station at midnight (Draft)",
		Subtitle: "Working draft — testing auto-save and editing in Tibeb Studio.",
		Category: "FICTION",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "This draft is still taking shape. Open it in Tibeb Studio to edit, upload images, or publish live."}}},
		}),
		ContentHTML:     "<p>This draft is still taking shape. Open it in Tibeb Studio to edit, upload images, or publish live.</p>",
		Excerpt:         "Working draft — testing auto-save and editing in Tibeb Studio.",
		ReadingTimeMins: 2,
		Status:          "draft",
		Audience:        "free",
	}, []string{"fiction"})

	_ = ensureArticle(models.Article{
		AuthorID: lina.ID,
		Slug:     "sunday-letters-from-the-train-scheduled",
		Title:    "Sunday letters from the train (Scheduled)",
		Subtitle: "Queued for automatic publication by the Go background scheduler.",
		Category: "ESSAY",
		ContentJSON: docFromBlocks([]map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Scheduled to go live automatically when scheduled_at arrives."}}},
		}),
		ContentHTML:     "<p>Scheduled to go live automatically when scheduled_at arrives.</p>",
		Excerpt:         "Queued for automatic publication by the Go background scheduler.",
		ReadingTimeMins: 3,
		Status:          "scheduled",
		Audience:        "free",
		ScheduledAt:     schedAhead(48),
	}, []string{"essays"})

	// 5. Seed Discussion Threads & Nested Comments (idempotent check by title)
	ensureThread := func(channel models.Channel, author models.User, linked *models.Article, title, body string, pinned bool, upvotes int) models.DiscussionThread {
		var t models.DiscussionThread
		if err := db.Where("channel_id = ? AND title = ?", channel.ID, title).First(&t).Error; err == nil {
			return t
		}
		var lid *uuid.UUID
		if linked != nil {
			id := linked.ID
			lid = &id
		}
		t = models.DiscussionThread{
			ChannelID:       channel.ID,
			AuthorID:        author.ID,
			LinkedArticleID: lid,
			Title:           title,
			Body:            body,
			IsPinned:        pinned,
			UpvotesCount:    upvotes,
		}
		db.Create(&t)
		return t
	}

	if chDisc, ok := htChannels["discussion"]; ok {
		t1 := ensureThread(chDisc, hanna, &art1,
			"This week's prompt: write about a ritual you never explain",
			"Share a paragraph or a link to your draft. What everyday ritual holds your week together?",
			true, 24,
		)
		var cCount int64
		db.Model(&models.Comment{}).Where("thread_id = ?", t1.ID).Count(&cCount)
		if cCount == 0 {
			c1 := models.Comment{
				AuthorID:     samuel.ID,
				ThreadID:     &t1.ID,
				Depth:        0,
				Body:         "Every Friday evening I sharpen two cedar pencils and copy three favorite paragraphs from the week into a paper notebook.",
				UpvotesCount: 7,
			}
			db.Create(&c1)
			db.Create(&models.Comment{
				AuthorID:     hanna.ID,
				ThreadID:     &t1.ID,
				ParentID:     &c1.ID,
				Depth:        1,
				Body:         "Copying sentences by hand teaches rhythm faster than any craft book.",
				UpvotesCount: 5,
			})
			db.Model(&t1).Update("replies_count", 2)
		}

		t2 := ensureThread(chDisc, samuel, nil,
			"How do you edit without losing the voice?",
			"Whenever I tighten a 2,000-word essay down to 1,200 words, I worry it starts sounding like a press release. What's your rule?",
			false, 11,
		)
		db.Model(&models.Comment{}).Where("thread_id = ?", t2.ID).Count(&cCount)
		if cCount == 0 {
			db.Create(&models.Comment{
				AuthorID:     hanna.ID,
				ThreadID:     &t2.ID,
				Depth:        0,
				Body:         "Read it aloud, then cut the first line. Keep every concrete image and cut the throat-clearing.",
				UpvotesCount: 9,
			})
			db.Model(&t2).Update("replies_count", 1)
		}
	}

	if chPrint, ok := srChannels["print-templates"]; ok {
		ensureThread(chPrint, samuel, &art2,
			"Share your favorite A4 vs A5 PDF margins",
			"I keep coming back to 16mm margins on A5 Zine with Clean Sans at 10pt—super readable on a tablet or folded pamphlet.",
			true, 15,
		)
	}
	if chEd, ok := arChannels["weekend-editions"]; ok {
		ensureThread(chEd, dawit, &art3,
			"Weekend Digest: Craft, Memory & Slow Software",
			"Just bundled three essays into our first Archival Room reading list—check the Curated tab or export it straight to PDF.",
			true, 18,
		)
	}

	// 6. Seed Article Comments & Reader Highlights + Bookmarks + Follows
	var artCommentCount int64
	db.Model(&models.Comment{}).Where("article_id = ?", art1.ID).Count(&artCommentCount)
	if artCommentCount == 0 {
		rootC := models.Comment{
			AuthorID:     mira.ID,
			ArticleID:    &art1.ID,
			Depth:        0,
			Body:         "The idea of Abol as honesty in the first draft completely changed how I approach morning pages.",
			UpvotesCount: 6,
		}
		db.Create(&rootC)
		db.Create(&models.Comment{
			AuthorID:     hanna.ID,
			ArticleID:    &art1.ID,
			ParentID:     &rootC.ID,
			Depth:        1,
			Body:         "So glad that resonated, Mira! Give the rough draft permission to stay unpolished.",
			UpvotesCount: 4,
		})
	}

	var hlCount int64
	db.Model(&models.Highlight{}).Where("user_id = ? AND article_id = ?", mira.ID, art1.ID).Count(&hlCount)
	if hlCount == 0 {
		db.Create(&models.Highlight{
			UserID:       mira.ID,
			ArticleID:    art1.ID,
			SelectedText: "Good editing is not about sounding clever; it is hospitality for the reader.",
			Note:         "Keep this line in my Sunday PDF print.",
			IsPublic:     true,
		})
	}

	// Pre-populate follows & bookmarks so Following / Library work immediately
	db.FirstOrCreate(&models.Follow{FollowerID: mira.ID, FollowingID: hanna.ID})
	db.FirstOrCreate(&models.Follow{FollowerID: mira.ID, FollowingID: lina.ID})
	db.FirstOrCreate(&models.Follow{FollowerID: creed47.ID, FollowingID: hanna.ID})
	db.FirstOrCreate(&models.Follow{FollowerID: creed47.ID, FollowingID: samuel.ID})

	db.FirstOrCreate(&models.Bookmark{UserID: mira.ID, ArticleID: art1.ID})
	db.FirstOrCreate(&models.Bookmark{UserID: mira.ID, ArticleID: art4.ID})
	db.FirstOrCreate(&models.Bookmark{UserID: creed47.ID, ArticleID: art1.ID})
	db.FirstOrCreate(&models.Bookmark{UserID: creed47.ID, ArticleID: art2.ID})

	// 7. Seed Curated Collections
	ensureCollection := func(slug, title, desc string, curator models.User, items []struct {
		art  models.Article
		note string
	}) {
		var col models.CuratedCollection
		if err := db.Where("slug = ?", slug).First(&col).Error; err != nil {
			col = models.CuratedCollection{
				CuratorID:   curator.ID,
				Slug:        slug,
				Title:       title,
				Description: desc,
				IsPublic:    true,
			}
			db.Create(&col)
		}
		for idx, it := range items {
			db.FirstOrCreate(&models.CollectionItem{
				CollectionID: col.ID,
				ArticleID:    it.art.ID,
				Position:     idx,
				CuratorNote:  it.note,
			})
		}
	}

	ensureCollection(
		"sunday-slow-reading-vol-1",
		"Sunday Slow Reading · Vol. 1",
		"Three essays on craft, ritual, and designing words meant to outlast the feed—ready to bundle into a single PDF edition.",
		hanna,
		[]struct {
			art  models.Article
			note string
		}{
			{art1, "Start here with a warm cup."},
			{art2, "Why print craft belongs on the web."},
			{art3, "On the meaning of tibeb."},
		},
	)
	ensureCollection(
		"roots-and-horizons-weekend-digest",
		"Roots & Horizons · Weekend Digest",
		"Curated by Dawit: fiction, food writing, and resilient software engineering for offline weekend reading.",
		dawit,
		[]struct {
			art  models.Article
			note string
		}{
			{art4, "Rainy-afternoon fiction from Addis."},
			{art6, "A love letter to seasonal patience."},
			{art5, "How to keep digital reading resilient."},
		},
	)

	// 8. Seed Substack-Style Monetization Plans, Staff Picks, Subscriptions, Earnings & Audit Trail
	ensurePlan := func(writer models.User, tagline, benefits string, monthly, annual, founding int) {
		var p models.WriterSubscriptionPlan
		if err := db.Where("writer_id = ?", writer.ID).First(&p).Error; err != nil {
			db.Create(&models.WriterSubscriptionPlan{
				WriterID:           writer.ID,
				Enabled:            true,
				Tagline:            tagline,
				BenefitsText:       benefits,
				MonthlyPriceCents:  monthly,
				AnnualPriceCents:   annual,
				FoundingPriceCents: founding,
				Currency:           "USD",
			})
		}
	}
	ensurePlan(hanna,
		"Weekly essays on slow writing, craft rituals, and print-ready Sunday editions.",
		"Subscriber-only longform essays, full archive access, Hanna's Table prompts, and Addis Two-Column PDF editions.",
		600, 6000, 15000,
	)
	ensurePlan(samuel,
		"Deep dives on durable software architecture, Go systems, and digital typography.",
		"Paid engineering essays, annotated system diagrams, Slow Readers circle access, and Indigo Pocket Zine PDFs.",
		800, 8000, 18000,
	)
	ensurePlan(lina,
		"Serialized short fiction, rainy-day dispatches, and poetry chapbooks.",
		"Early serialized chapters, voice notes on craft, and collectible printable zine booklets.",
		500, 5000, 12000,
	)
	ensurePlan(creed47,
		"Behind-the-scenes essays on building humane publishing tools and print presses.",
		"Architecture letters, roadmap discussions, and custom typesetting templates.",
		700, 7000, 16000,
	)

	// Mark 2 essays as Medium-style Staff Picks (idempotent: only if none featured yet)
	var featuredCnt int64
	db.Model(&models.Article{}).Where("is_featured = true").Count(&featuredCnt)
	if featuredCnt == 0 {
		featAt := now.Add(-18 * time.Hour)
		db.Model(&models.Article{}).Where("id IN ?", []uuid.UUID{art1.ID, art2.ID}).
			Updates(map[string]interface{}{"is_featured": true, "featured_at": &featAt})
	}

	// Mark 2 essays as Substack-style paid subscriber essays (idempotent: only if none paid yet)
	var paidArtCnt int64
	db.Model(&models.Article{}).Where("audience = ?", "paid").Count(&paidArtCnt)
	if paidArtCnt == 0 {
		db.Model(&models.Article{}).Where("id IN ?", []uuid.UUID{art2.ID, art6.ID}).
			Update("audience", "paid")
	}

	// Seed realistic Subscriptions, Transactions & Payouts (idempotent: only if table empty)
	var subCnt int64
	db.Model(&models.WriterSubscription{}).Count(&subCnt)
	if subCnt == 0 {
		seedSub := func(writer, reader models.User, tier, status string, priceCents int, daysAgo int, srcArt *models.Article) {
			started := now.AddDate(0, 0, -daysAgo)
			var periodEnd *time.Time
			var canceledAt *time.Time
			if tier == "monthly" {
				pe := started.AddDate(0, 1, 0)
				periodEnd = &pe
			} else if tier == "annual" || tier == "founding" {
				pe := started.AddDate(1, 0, 0)
				periodEnd = &pe
			}
			if status == "canceled" {
				ca := started.AddDate(0, 0, 6)
				canceledAt = &ca
			}
			var srcID *uuid.UUID
			if srcArt != nil {
				id := srcArt.ID
				srcID = &id
			}
			sub := models.WriterSubscription{
				WriterID:         writer.ID,
				SubscriberID:     reader.ID,
				Tier:             tier,
				Status:           status,
				PriceCents:       priceCents,
				SourceArticleID:  srcID,
				StartedAt:        started,
				CurrentPeriodEnd: periodEnd,
				CanceledAt:       canceledAt,
				CreatedAt:        started,
			}
			if err := db.Create(&sub).Error; err != nil {
				return
			}
			if priceCents > 0 {
				fee := (priceCents * 10) / 100
				net := priceCents - fee
				db.Create(&models.SubscriptionTransaction{
					SubscriptionID:   sub.ID,
					WriterID:         writer.ID,
					SubscriberID:     reader.ID,
					ArticleID:        srcID,
					Tier:             tier,
					GrossCents:       priceCents,
					PlatformFeeCents: fee,
					WriterNetCents:   net,
					Status:           "succeeded",
					CreatedAt:        started,
				})
			}
		}

		// Hanna's subscribers (strong mix of founding, annual, monthly, free)
		seedSub(hanna, creed47, "founding", "active", 15000, 22, &art1)
		seedSub(hanna, samuel, "annual", "active", 6000, 17, &art1)
		seedSub(hanna, dawit, "monthly", "active", 600, 11, &art6)
		seedSub(hanna, lina, "monthly", "active", 600, 6, &art6)
		seedSub(hanna, mira, "free", "active", 0, 4, &art1) // Mira is free on Hanna -> can test paywall on art6!

		// Samuel's subscribers
		seedSub(samuel, creed47, "annual", "active", 8000, 19, &art2)
		seedSub(samuel, hanna, "monthly", "active", 800, 12, &art2)
		seedSub(samuel, dawit, "monthly", "active", 800, 5, &art5)
		seedSub(samuel, lina, "monthly", "canceled", 800, 25, &art2) // Realistic churn data

		// Lina's subscribers
		seedSub(lina, hanna, "annual", "active", 5000, 14, &art4)
		seedSub(lina, mira, "monthly", "active", 500, 8, &art4)
		seedSub(lina, dawit, "free", "active", 0, 3, &art4)

		// Creed47's subscribers
		seedSub(creed47, hanna, "annual", "active", 7000, 15, &art3)
		seedSub(creed47, samuel, "monthly", "active", 700, 7, &art3)

		// Seed historical paid-out settlement for Hanna (leaves remaining balance as pending payout!)
		paidAt := now.AddDate(0, 0, -10)
		db.Create(&models.WriterPayout{
			WriterID:    hanna.ID,
			AmountCents: 13500,
			Status:      "paid",
			PeriodLabel: "Previous Month Settlement",
			PaidAt:      &paidAt,
			CreatedAt:   paidAt,
		})
	}

	// Seed sample NewsletterExports spread over last 14 days so PDF analytics has rich rows
	var expCnt int64
	db.Model(&models.NewsletterExport{}).Count(&expCnt)
	if expCnt == 0 {
		seedExport := func(u models.User, tpl models.PDFTemplate, title string, artIDs []uuid.UUID, size int, daysAgo int) {
			created := now.AddDate(0, 0, -daysAgo)
			db.Create(&models.NewsletterExport{
				UserID:           u.ID,
				TemplateID:       &tpl.ID,
				TemplateName:     tpl.Name,
				Title:            title,
				ArticleIDsJSON:   mustJSON(artIDs),
				TemplateSnapshot: tpl.ConfigJSON,
				FileSizeBytes:    size,
				CreatedAt:        created,
			})
		}
		seedExport(mira, manuscriptTpl, "Sunday Slow Reading · Vol. 1", []uuid.UUID{art1.ID, art3.ID}, 168420, 9)
		seedExport(dawit, addisTwoColTpl, "Roots & Horizons · Weekend Digest", []uuid.UUID{art4.ID, art5.ID}, 214800, 5)
		seedExport(creed47, addisTwoColTpl, "Coffee Ceremony & Slow Writing", []uuid.UUID{art1.ID}, 132640, 2)
	}

	// Seed an initial audit log entry so Admin Audit Trail isn't empty
	var auditCnt int64
	db.Model(&models.AdminAuditLog{}).Count(&auditCnt)
	if auditCnt == 0 {
		db.Create(&models.AdminAuditLog{
			AdminID:     creed47.ID,
			Action:      "article.updated",
			TargetType:  "article",
			TargetID:    art1.ID.String(),
			TargetLabel: art1.Title,
			Details:     "boosted as Staff Pick",
			CreatedAt:   now.Add(-18 * time.Hour),
		})
	}

	// Keep circles.members_count accurately synced with real circle_members rows
	var allCircles []models.Circle
	db.Find(&allCircles)
	for _, ci := range allCircles {
		var realCnt int64
		db.Model(&models.CircleMember{}).Where("circle_id = ?", ci.ID).Count(&realCnt)
		if int(realCnt) != ci.MembersCount {
			db.Model(&models.Circle{}).Where("id = ?", ci.ID).Update("members_count", int(realCnt))
		}
	}

	// 9. Seed Payment Gateways, Global Payment Settings, Writer Payout Accounts & Initial Platform Settlement
	var settingsCnt int64
	db.Model(&models.PlatformPaymentSettings{}).Count(&settingsCnt)
	if settingsCnt == 0 {
		db.Create(&models.PlatformPaymentSettings{
			ID:                      1,
			PlatformFeeBps:          1000, // 10%
			FlatFeeCents:            0,
			DefaultCurrency:         "USD",
			ExchangeRatesJSON:       mustJSON(map[string]float64{"USD": 1.0, "ETB": 125.0, "EUR": 0.92, "GBP": 0.79, "KES": 129.0, "NGN": 1550.0}),
			AutoPayoutEnabled:       true,
			PayoutCadence:           "instant",
			PayoutHoldDays:          0,
			MinPayoutCents:          500,
			PlatformTreasuryName:    "Tibeb Platform Treasury",
			PlatformTreasuryMethod:  "bank_settlement",
			PlatformTreasuryAccount: "Merchant Settlement Account ••••4820",
			AutoSweepPlatformFees:   true,
			AllowFreeTier:           true,
			AllowFoundingTier:       true,
		})
	}

	// Only seed starter gateways when table is empty (Admin maintains full CRUD afterwards!)
	var gwCnt int64
	db.Model(&models.PaymentGateway{}).Count(&gwCnt)
	if gwCnt == 0 {
		starterGateways := []models.PaymentGateway{
			{
				Code:                    "sandbox",
				ProviderType:            "sandbox",
				DisplayName:             "Instant Demo Checkout",
				Description:             "Instant simulated checkout & automated payout demo (Admin can disable or remove anytime).",
				BadgeText:               "Instant",
				AccentColor:             "#1B6B4F",
				Enabled:                 true,
				Mode:                    "test",
				SortOrder:               1,
				SupportsCheckout:        true,
				SupportsPayouts:         true,
				SupportsNativeSplit:     true,
				SupportedCurrenciesJSON: mustJSON([]string{"USD"}),
				PublicConfigJSON:        mustJSON(map[string]string{}),
			},
			{
				Code:                    "manual-cbe-telebirr",
				ProviderType:            "manual_bank",
				DisplayName:             "CBE / Telebirr Bank Transfer",
				Description:             "Pay in ETB via Commercial Bank of Ethiopia or Telebirr and submit your transfer reference.",
				BadgeText:               "ETB Local",
				AccentColor:             "#6D3354",
				Enabled:                 true,
				Mode:                    "live",
				SortOrder:               2,
				SupportsCheckout:        true,
				SupportsPayouts:         false,
				SupportsNativeSplit:     false,
				SupportedCurrenciesJSON: mustJSON([]string{"ETB", "USD"}),
				PublicConfigJSON: mustJSON(map[string]string{
					"bank_name":           "Commercial Bank of Ethiopia (CBE)",
					"account_name":        "Tibeb Publishing PLC",
					"account_number":      "1000482910445",
					"mobile_money_number": "+251 911 004 820 (Telebirr)",
					"instructions":        "Transfer the shown ETB amount via CBE Mobile or Telebirr, then enter your transaction reference (e.g. FT26120...) below for fast verification.",
				}),
			},
			{
				Code:                    "chapa",
				ProviderType:            "chapa",
				DisplayName:             "Chapa (Telebirr · CBE · Cards)",
				Description:             "Ethiopian & international cards, Telebirr, CBE Birr, and Amole with automated writer transfers.",
				BadgeText:               "Ethiopia",
				AccentColor:             "#252E5B",
				Enabled:                 false,
				Mode:                    "test",
				SortOrder:               3,
				SupportsCheckout:        true,
				SupportsPayouts:         true,
				SupportsNativeSplit:     true,
				SupportedCurrenciesJSON: mustJSON([]string{"ETB", "USD"}),
				PublicConfigJSON:        mustJSON(map[string]string{}),
			},
			{
				Code:                    "stripe",
				ProviderType:            "stripe",
				DisplayName:             "Stripe (Cards & Apple Pay)",
				Description:             "Global credit/debit cards & Apple Pay with Stripe Connect automatic revenue split.",
				BadgeText:               "Global Cards",
				AccentColor:             "#252E5B",
				Enabled:                 false,
				Mode:                    "test",
				SortOrder:               4,
				SupportsCheckout:        true,
				SupportsPayouts:         true,
				SupportsNativeSplit:     true,
				SupportedCurrenciesJSON: mustJSON([]string{"USD", "EUR", "GBP"}),
				PublicConfigJSON:        mustJSON(map[string]string{}),
			},
		}
		for i := range starterGateways {
			db.Create(&starterGateways[i])
		}
	}

	// Seed WriterPayoutAccount rows so automated writer payouts work out of the box
	ensurePayoutAcct := func(w models.User, method, bankName, masked, cur string) {
		var a models.WriterPayoutAccount
		if err := db.Where("writer_id = ?", w.ID).First(&a).Error; err != nil {
			db.Create(&models.WriterPayoutAccount{
				WriterID:            w.ID,
				PayoutMethod:        method,
				BankName:            bankName,
				AccountHolderName:   w.DisplayName,
				AccountNumberMasked: masked,
				Currency:            cur,
				AutoPayoutEnabled:   true,
				Verified:            true,
			})
		}
	}
	ensurePayoutAcct(hanna, "sandbox", "CBE / Auto-Settlement", "1000••••4421", "USD")
	ensurePayoutAcct(samuel, "sandbox", "Stripe Connect Auto", "acct••••8812", "USD")
	ensurePayoutAcct(lina, "sandbox", "Telebirr Auto", "+251••••9901", "USD")
	ensurePayoutAcct(creed47, "sandbox", "Tibeb Founder Account", "1000••••4820", "USD")

	// Seed an initial PlatformSettlement entry representing historical platform fee collection
	var platSetCnt int64
	db.Model(&models.PlatformSettlement{}).Count(&platSetCnt)
	if platSetCnt == 0 {
		settledAt := now.AddDate(0, 0, -10)
		db.Create(&models.PlatformSettlement{
			GatewayCode:        "sandbox",
			AmountCents:        2100,
			Currency:           "USD",
			SettlementType:     "auto_sweep",
			DestinationLabel:   "Tibeb Platform Treasury (Merchant Settlement Account ••••4820)",
			ProviderTransferID: "TIBEB-FEE-INITIAL",
			Status:             "settled",
			PeriodLabel:        "Previous Month · Platform Cut",
			SettledAt:          &settledAt,
			CreatedAt:          settledAt,
		})
	}
}
