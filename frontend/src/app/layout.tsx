import type { Metadata, Viewport } from "next";
import {
  Fraunces,
  Newsreader,
  Plus_Jakarta_Sans,
  Noto_Sans_Ethiopic,
} from "next/font/google";
import "./globals.css";
import { AuthProvider } from "@/lib/auth-context";

const fraunces = Fraunces({
  subsets: ["latin"],
  variable: "--font-fraunces",
  display: "swap",
});

const newsreader = Newsreader({
  subsets: ["latin"],
  variable: "--font-newsreader",
  display: "swap",
});

const jakarta = Plus_Jakarta_Sans({
  subsets: ["latin"],
  variable: "--font-jakarta",
  display: "swap",
});

const ethiopic = Noto_Sans_Ethiopic({
  subsets: ["ethiopic"],
  weight: ["400", "600", "700"],
  variable: "--font-ethiopic",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Tibeb · ጥበብ — Write it well. Gather around it.",
  description:
    "Long-form writing, PDF digital newsletters you design yourself, and community circles for readers, writers, and curators.",
  appleWebApp: {
    capable: true,
    statusBarStyle: "default",
    title: "Tibeb",
  },
};

export const viewport: Viewport = {
  themeColor: "#252E5B",
  width: "device-width",
  initialScale: 1,
  viewportFit: "cover",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${fraunces.variable} ${newsreader.variable} ${jakarta.variable} ${ethiopic.variable}`}
    >
      <body className="antialiased">
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}
