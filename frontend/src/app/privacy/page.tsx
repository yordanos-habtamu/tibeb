import type { Metadata } from "next";
import Link from "next/link";
import { LegalDocumentLayout, LegalSection } from "@/components/LegalDocumentLayout";

export const metadata: Metadata = {
  title: "Privacy Policy — Tibeb · ጥበብ",
  description:
    "How Tibeb collects, uses, secures, and lets you control your personal data, sessions, cookies, uploads, and payment records.",
};

const SECTIONS: LegalSection[] = [
  {
    id: "overview",
    title: "Overview & Our Commitment",
    body: (
      <>
        <p>
          At <strong>Tibeb · ጥበብ</strong> (&ldquo;Tibeb&rdquo;, &ldquo;we&rdquo;,
          &ldquo;our&rdquo;, or &ldquo;us&rdquo;), we believe a calm reading and writing platform
          should respect your attention and your privacy. We do not sell your personal information
          or run invasive third-party advertising trackers.
        </p>
        <p>
          This Privacy Policy explains what information we collect when you use Tibeb, how we use
          and protect it, and the choices you have. It works alongside our{" "}
          <Link href="/terms" className="text-[#B55029] font-semibold underline underline-offset-4">
            Terms of Service
          </Link>
          .
        </p>
      </>
    ),
  },
  {
    id: "information-collected",
    title: "Information We Collect",
    body: (
      <>
        <p>Depending on how you use Tibeb, we collect the following categories of information:</p>
        <ul className="list-disc pl-5 space-y-2">
          <li>
            <strong>Account &amp; Profile Information:</strong> Your display name, username, email
            address, optional bio, avatar image, selected roles (Reader, Writer, Curator), and
            chosen topic preferences. Passwords are never stored in plain text—they are hashed using{" "}
            <code className="font-mono text-xs bg-[#E8DEC9] px-1.5 py-0.5 rounded">Argon2id</code>.
          </li>
          <li>
            <strong>Optional Google Sign-In Data:</strong> If you choose to sign in with Google
            OAuth 2.0, we receive your Google account identifier, email address, display name, and
            profile photo to create or link your Tibeb account.
          </li>
          <li>
            <strong>Content &amp; Reading Activity:</strong> Articles, drafts, uploaded images,
            bookmarks, text highlights, reactions, comments, circle memberships, discussion threads,
            curated collections, custom PDF templates, and newsletter export history.
          </li>
          <li>
            <strong>Subscriptions &amp; Creator Payouts:</strong> Subscription tier selections,
            checkout references, payment status, and—if you are a monetized writer—the payout
            destination details you provide in Writer Studio (such as mobile money handle or bank
            account details). Sensitive payment card numbers are handled directly by third-party
            payment processors and are not stored on Tibeb servers.
          </li>
          <li>
            <strong>Session &amp; Security Metadata:</strong> When you sign in, we record your IP
            address, browser user-agent string, and last active timestamp so you can view and revoke
            active sessions and so we can detect unauthorized access.
          </li>
        </ul>
      </>
    ),
  },
  {
    id: "how-we-use",
    title: "How We Use Your Information",
    body: (
      <ul className="list-disc pl-5 space-y-1.5">
        <li>Authenticate your account, maintain active sessions, and verify email ownership.</li>
        <li>
          Personalize your reading feed based on your chosen topics, followed writers, and joined
          circles.
        </li>
        <li>
          Publish essays, render custom PDF editions with embedded typography and QR backlinks, and
          save your library bookmarks and highlights.
        </li>
        <li>
          Process writer subscriptions, verify payment webhooks, and disburse writer payouts and
          receipts.
        </li>
        <li>
          Enforce our Terms of Service, moderate community circles, prevent spam or payment fraud,
          and troubleshoot technical errors.
        </li>
      </ul>
    ),
  },
  {
    id: "cookies-pwa",
    title: "Cookies & Offline PWA Storage",
    body: (
      <>
        <p>
          Tibeb uses strictly necessary, first-party cookies—proxied on the same origin as the web
          app—to keep you signed in securely:
        </p>
        <ul className="list-disc pl-5 space-y-1.5">
          <li>
            <strong>Authentication Cookies:</strong>{" "}
            <code className="font-mono text-xs bg-[#E8DEC9] px-1.5 py-0.5 rounded">HttpOnly</code>{" "}
            access and rotating refresh tokens protected with{" "}
            <code className="font-mono text-xs bg-[#E8DEC9] px-1.5 py-0.5 rounded">Secure</code>{" "}
            and{" "}
            <code className="font-mono text-xs bg-[#E8DEC9] px-1.5 py-0.5 rounded">
              SameSite=Lax
            </code>{" "}
            flags in production.
          </li>
          <li>
            <strong>OAuth State Cookie:</strong> A short-lived (10-minute) CSRF protection cookie
            used only when signing in with Google.
          </li>
          <li>
            <strong>Offline Reading Cache:</strong> When installed or used as a Progressive Web App
            (PWA), our service worker caches visited pages and static assets locally in your browser
            so you can read offline. API requests (<code className="font-mono text-xs">/api/*</code>
            ) are excluded from the static service-worker cache.
          </li>
        </ul>
        <p>We do not set third-party advertising or cross-site behavioral tracking cookies.</p>
      </>
    ),
  },
  {
    id: "third-parties",
    title: "Infrastructure & Service Providers",
    body: (
      <>
        <p>
          We share data only with trusted infrastructure and payment partners strictly necessary to
          run Tibeb:
        </p>
        <ul className="list-disc pl-5 space-y-1.5">
          <li>
            <strong>Hosting &amp; Database:</strong> Application hosting on Render and managed
            PostgreSQL database storage on Neon (encrypted in transit via TLS/SSL).
          </li>
          <li>
            <strong>Media Storage:</strong> Uploaded essay images and avatars stored on Cloudflare
            R2 object storage (when configured) or application storage.
          </li>
          <li>
            <strong>Authentication &amp; Email:</strong> Optional Google OAuth 2.0 for social login
            and transactional email providers (such as Resend) for verification and password-reset
            codes.
          </li>
          <li>
            <strong>Payment Processors:</strong> Payment gateways enabled by Tibeb administrators
            (such as Stripe, Chapa, Telebirr, Flutterwave, Paystack, or PayPal) to complete
            checkouts and disburse writer payouts.
          </li>
        </ul>
        <p>
          We may also disclose information if required by applicable law, court order, or to protect
          the safety and rights of Tibeb users.
        </p>
      </>
    ),
  },
  {
    id: "security",
    title: "Data Security",
    body: (
      <>
        <p>
          We protect your account and platform data using layered technical safeguards, including
          Argon2id password hashing, rotating refresh tokens with reuse detection, HTTPS/TLS
          encryption in transit, role-based access control, and{" "}
          <code className="font-mono text-xs bg-[#E8DEC9] px-1.5 py-0.5 rounded">AES-256-GCM</code>{" "}
          encryption at rest for configured payment gateway credentials.
        </p>
        <p>
          No online service can guarantee absolute security, so we encourage using a strong, unique
          password and reviewing your active sessions regularly.
        </p>
      </>
    ),
  },
  {
    id: "retention-rights",
    title: "Data Retention & Your Privacy Rights",
    body: (
      <>
        <p>
          We retain your account data and published content while your account remains active. You
          may edit your profile, change roles or topic preferences, delete your articles,
          highlights, collections, or PDF templates, and revoke active sessions directly within
          Tibeb.
        </p>
        <p>
          Depending on your location (including under GDPR, CCPA, and similar privacy laws), you may
          request access to, correction of, export of, or permanent deletion of your personal data
          by emailing{" "}
          <a
            href="mailto:tibeb.notify@gmail.com"
            className="text-[#B55029] font-semibold underline underline-offset-4"
          >
            tibeb.notify@gmail.com
          </a>
          . Please note that certain financial transaction and payout records may be retained as
          required for accounting, tax, or fraud-prevention obligations.
        </p>
      </>
    ),
  },
  {
    id: "children",
    title: "Children's Privacy",
    body: (
      <p>
        Tibeb is not directed to children under 13 (or the applicable age of digital consent in your
        jurisdiction), and we do not knowingly collect personal information from children. If you
        believe a child has provided us personal information, please contact{" "}
        <a
          href="mailto:tibeb.notify@gmail.com"
          className="text-[#B55029] font-semibold underline underline-offset-4"
        >
          tibeb.notify@gmail.com
        </a>{" "}
        and we will promptly delete it.
      </p>
    ),
  },
  {
    id: "updates",
    title: "International Transfers & Policy Updates",
    body: (
      <>
        <p>
          Because our cloud infrastructure operates globally (including in the United States), your
          information may be processed in jurisdictions other than your own, protected by the
          technical safeguards described in this policy.
        </p>
        <p>
          We may revise this Privacy Policy as we add features or respond to legal requirements. Any
          updates will be posted here with a revised &ldquo;Effective &amp; Last Updated&rdquo;
          date.
        </p>
      </>
    ),
  },
  {
    id: "contact",
    title: "Contact Us",
    body: (
      <p>
        For privacy questions, data export requests, or account deletion requests, email{" "}
        <a
          href="mailto:tibeb.notify@gmail.com"
          className="text-[#B55029] font-semibold underline underline-offset-4"
        >
          tibeb.notify@gmail.com
        </a>
        .
      </p>
    ),
  },
];

export default function PrivacyPage() {
  return (
    <LegalDocumentLayout
      activeDoc="privacy"
      eyebrow="Tibeb Legal"
      title="Privacy Policy"
      subtitle="Transparent details on what data Tibeb collects, why we need it, how it is protected, and how you stay in control."
      effectiveDate="December 19, 2026"
      sections={SECTIONS}
    />
  );
}
