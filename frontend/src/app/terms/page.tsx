import type { Metadata } from "next";
import Link from "next/link";
import { LegalDocumentLayout, LegalSection } from "@/components/LegalDocumentLayout";

export const metadata: Metadata = {
  title: "Terms of Service — Tibeb · ጥበብ",
  description:
    "Terms governing your use of Tibeb, including publishing, community circles, custom PDF newsletter exports, paid writer subscriptions, and creator payouts.",
};

const SECTIONS: LegalSection[] = [
  {
    id: "acceptance",
    title: "Acceptance of Terms & Eligibility",
    body: (
      <>
        <p>
          Welcome to <strong>Tibeb · ጥበብ</strong> (&ldquo;Tibeb&rdquo;, &ldquo;we&rdquo;,
          &ldquo;our&rdquo;, or &ldquo;us&rdquo;). By creating an account, browsing essays,
          publishing content, exporting PDF editions, joining community circles, or subscribing to
          writers on Tibeb, you agree to be bound by these Terms of Service (&ldquo;Terms&rdquo;)
          and our{" "}
          <Link href="/privacy" className="text-[#B55029] font-semibold underline underline-offset-4">
            Privacy Policy
          </Link>
          .
        </p>
        <p>
          You must be at least 13 years old (or the minimum age of digital consent in your country,
          if higher) to use Tibeb. If you enable paid subscriptions or creator payouts, you confirm
          that you are legally able to enter into binding financial agreements in your jurisdiction.
        </p>
      </>
    ),
  },
  {
    id: "accounts-roles",
    title: "Accounts, Roles & Security",
    body: (
      <>
        <p>
          Tibeb supports multi-role accounts so you can act as a <strong>Reader</strong>,{" "}
          <strong>Writer</strong>, and <strong>Curator</strong> from a single profile. You agree to
          provide accurate registration details, choose a username that does not impersonate another
          person or organization, and keep your login credentials confidential.
        </p>
        <p>
          You are responsible for all activity occurring under your account. You can review and
          revoke active sessions at any time from your account settings. Notify us promptly at{" "}
          <a
            href="mailto:tibeb.notify@gmail.com"
            className="text-[#B55029] font-semibold underline underline-offset-4"
          >
            tibeb.notify@gmail.com
          </a>{" "}
          if you suspect unauthorized access.
        </p>
      </>
    ),
  },
  {
    id: "content-ownership",
    title: "Your Content & License to Tibeb",
    body: (
      <>
        <p>
          <strong>You own what you write.</strong> Writers, curators, and circle participants retain
          full ownership and copyright in the essays, drafts, images, comments, discussion threads,
          curated collections, and custom PDF templates they create on Tibeb.
        </p>
        <p>
          By publishing or uploading content to Tibeb, you grant us a non-exclusive, worldwide,
          royalty-free license to host, store, typeset into PDF editions, cache for offline PWA
          reading, display, and distribute your content solely as needed to operate, promote within
          Tibeb, and improve the platform—according to the audience controls you select (such as
          public, free subscribers, or paid subscribers).
        </p>
        <p>
          You represent that you have all rights necessary to publish your content and that it does
          not infringe any third-party copyright, trademark, privacy, or other legal right.
        </p>
      </>
    ),
  },
  {
    id: "subscriptions-payouts",
    title: "Paid Subscriptions, Payment Gateways & Writer Payouts",
    body: (
      <>
        <p>
          Writers may offer free and paid subscription tiers (monthly or annual) for member-only
          essays and editions. Payments are processed through third-party payment providers
          configured on Tibeb (such as Stripe, Chapa, Telebirr, Flutterwave, Paystack, PayPal, or
          verified bank transfers). Your use of any third-party payment provider is also subject to
          that provider&rsquo;s terms and policies.
        </p>
        <ul className="list-disc pl-5 space-y-1.5">
          <li>
            <strong>Revenue Share &amp; Fees:</strong> The applicable writer share and platform fee
            are transparently displayed on the writer&rsquo;s subscription checkout screen and in
            Writer Studio before purchase or publication.
          </li>
          <li>
            <strong>Writer Payouts:</strong> Eligible writer earnings are settled to the payout
            account configured in Writer Studio according to our minimum payout threshold and
            automated payout schedule. Writers are responsible for providing accurate payout details
            and reporting any taxes owed in their jurisdiction.
          </li>
          <li>
            <strong>Cancellations &amp; Refunds:</strong> Subscribers may cancel future renewals at
            any time; access continues through the end of the current paid period. Refunds for
            billing errors, duplicate charges, or unauthorized transactions can be requested by
            contacting{" "}
            <a
              href="mailto:tibeb.notify@gmail.com"
              className="text-[#B55029] font-semibold underline underline-offset-4"
            >
              tibeb.notify@gmail.com
            </a>
            .
          </li>
        </ul>
      </>
    ),
  },
  {
    id: "community-conduct",
    title: "Community Circles & Acceptable Use",
    body: (
      <>
        <p>
          Tibeb is built for thoughtful long-form writing and respectful conversation. You agree not
          to use Tibeb to:
        </p>
        <ul className="list-disc pl-5 space-y-1.5">
          <li>
            Publish or share unlawful content, harassment, hate speech, credible threats of
            violence, non-consensual intimate imagery, or exploitation of minors.
          </li>
          <li>
            Plagiarize other writers&rsquo; work, impersonate others, or engage in spam, phishing,
            fraud, or coordinated manipulation of upvotes, subscriptions, or payouts.
          </li>
          <li>
            Attempt to bypass paywalls, scrape user data in bulk, probe or disrupt our servers,
            payment webhooks, or authentication mechanisms, or upload malware.
          </li>
        </ul>
        <p>
          Platform administrators and circle moderators may remove violating content, hide threads,
          or suspend accounts to protect the community and comply with applicable law.
        </p>
      </>
    ),
  },
  {
    id: "pdf-exports",
    title: "Custom PDF Templates & Digital Editions",
    body: (
      <>
        <p>
          Tibeb provides built-in and user-customizable PDF print templates so readers and writers
          can export essays and curated digests for reading or printing. Public templates may be
          cloned and adapted by other Tibeb users.
        </p>
        <p>
          Exported PDFs of another writer&rsquo;s essay are intended for personal reading or
          archival use unless the author grants broader redistribution rights. You may not resell or
          republish paywalled PDF exports without the writer&rsquo;s explicit permission.
        </p>
      </>
    ),
  },
  {
    id: "ip-takedowns",
    title: "Intellectual Property & Copyright Notices",
    body: (
      <>
        <p>
          We respect the intellectual property rights of creators. If you believe content on Tibeb
          infringes your copyright or trademark, please email{" "}
          <a
            href="mailto:tibeb.notify@gmail.com"
            className="text-[#B55029] font-semibold underline underline-offset-4"
          >
            tibeb.notify@gmail.com
          </a>{" "}
          with: (a) identification of the copyrighted work, (b) the exact URL of the allegedly
          infringing content on Tibeb, (c) your contact information, and (d) a good-faith statement
          that the use is unauthorized. We review notices promptly and may remove infringing content
          and terminate repeat infringers.
        </p>
      </>
    ),
  },
  {
    id: "disclaimers",
    title: "Service Availability, Disclaimers & Limitation of Liability",
    body: (
      <>
        <p>
          Tibeb is provided on an &ldquo;as is&rdquo; and &ldquo;as available&rdquo; basis. While we
          strive for reliable uptime, offline PWA resilience, and accurate PDF rendering, we do not
          guarantee uninterrupted or error-free service, nor do we endorse the views expressed by
          independent writers or circle members.
        </p>
        <p>
          To the fullest extent permitted by law, Tibeb and its operators shall not be liable for
          indirect, incidental, special, consequential, or punitive damages, or any loss of profits,
          data, or goodwill arising from your use of the platform. Our aggregate liability for any
          claim relating to Tibeb will not exceed the greater of the fees you paid to Tibeb in the
          12 months preceding the claim or USD $50.
        </p>
      </>
    ),
  },
  {
    id: "termination-changes",
    title: "Termination & Changes to These Terms",
    body: (
      <>
        <p>
          You may stop using Tibeb or request deletion of your account at any time. We may suspend
          or terminate access if you materially breach these Terms, engage in payment fraud, or pose
          a security risk to other users.
        </p>
        <p>
          We may update these Terms from time to time as Tibeb evolves. When we make material
          changes, we will update the &ldquo;Effective &amp; Last Updated&rdquo; date at the top of
          this page and, where appropriate, notify active account holders. Continued use of Tibeb
          after updated Terms take effect constitutes acceptance.
        </p>
      </>
    ),
  },
  {
    id: "contact",
    title: "Contact",
    body: (
      <p>
        Questions about these Terms, billing, or community guidelines? Reach us at{" "}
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

export default function TermsPage() {
  return (
    <LegalDocumentLayout
      activeDoc="terms"
      eyebrow="Tibeb Legal"
      title="Terms of Service"
      subtitle="Clear, writer-first rules for reading, publishing, designing PDF editions, gathering in circles, and supporting creators on Tibeb."
      effectiveDate="December 19, 2026"
      sections={SECTIONS}
    />
  );
}
