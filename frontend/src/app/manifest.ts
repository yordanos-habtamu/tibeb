import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Tibeb · ጥበብ — Write it well. Gather around it.",
    short_name: "Tibeb",
    description:
      "Long-form writing, customizable PDF digital newsletters, and community circles for readers, writers, and curators.",
    start_url: "/feed",
    display: "standalone",
    background_color: "#F6F0E4",
    theme_color: "#252E5B",
    orientation: "portrait-primary",
    categories: ["books", "news", "social", "productivity"],
    icons: [
      {
        src: "/icons/icon-192.png",
        sizes: "192x192",
        type: "image/png",
        purpose: "any",
      },
      {
        src: "/icons/icon-512.png",
        sizes: "512x512",
        type: "image/png",
        purpose: "maskable",
      },
    ],
  };
}
