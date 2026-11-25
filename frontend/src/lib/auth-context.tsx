"use client";

import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import { apiFetch } from "./api";
import { RoleName, Topic, UserDTO } from "./types";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

interface AuthContextValue {
  user: UserDTO | null;
  preferredTopics: Topic[];
  loading: boolean;
  refreshMe: () => Promise<UserDTO | null>;
  logout: () => Promise<void>;
  hasRole: (role: RoleName) => boolean;
  canInstallPWA: boolean;
  installPWA: () => Promise<void>;
  isInstalledPWA: boolean;
}

const AuthContext = createContext<AuthContextValue>({
  user: null,
  preferredTopics: [],
  loading: true,
  refreshMe: async () => null,
  logout: async () => {},
  hasRole: () => false,
  canInstallPWA: false,
  installPWA: async () => {},
  isInstalledPWA: false,
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<UserDTO | null>(null);
  const [preferredTopics, setPreferredTopics] = useState<Topic[]>([]);
  const [loading, setLoading] = useState(true);
  const [installEvent, setInstallEvent] = useState<BeforeInstallPromptEvent | null>(null);
  const [isInstalledPWA, setIsInstalledPWA] = useState(false);

  const refreshMe = useCallback(async () => {
    try {
      const data = await apiFetch<{ user: UserDTO; preferred_topics: Topic[] }>("/me");
      setUser(data.user);
      setPreferredTopics(data.preferred_topics || []);
      return data.user;
    } catch {
      setUser(null);
      setPreferredTopics([]);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refreshMe();
  }, [refreshMe]);

  // Register Service Worker & listen for PWA installability
  useEffect(() => {
    if (typeof window === "undefined") return;
    if ("serviceWorker" in navigator) {
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    }
    if (window.matchMedia("(display-mode: standalone)").matches) {
      setIsInstalledPWA(true);
    }
    const onBeforeInstall = (e: Event) => {
      e.preventDefault();
      setInstallEvent(e as BeforeInstallPromptEvent);
    };
    const onInstalled = () => {
      setIsInstalledPWA(true);
      setInstallEvent(null);
    };
    window.addEventListener("beforeinstallprompt", onBeforeInstall);
    window.addEventListener("appinstalled", onInstalled);
    return () => {
      window.removeEventListener("beforeinstallprompt", onBeforeInstall);
      window.removeEventListener("appinstalled", onInstalled);
    };
  }, []);

  const logout = useCallback(async () => {
    try {
      await apiFetch("/auth/logout", { method: "POST" });
    } catch {}
    setUser(null);
    setPreferredTopics([]);
  }, []);

  const hasRole = useCallback(
    (role: RoleName) => {
      if (!user) return false;
      return user.is_admin || user.roles.includes(role);
    },
    [user]
  );

  const installPWA = useCallback(async () => {
    if (!installEvent) return;
    await installEvent.prompt();
    const res = await installEvent.userChoice;
    if (res.outcome === "accepted") {
      setInstallEvent(null);
    }
  }, [installEvent]);

  return (
    <AuthContext.Provider
      value={{
        user,
        preferredTopics,
        loading,
        refreshMe,
        logout,
        hasRole,
        canInstallPWA: !!installEvent && !isInstalledPWA,
        installPWA,
        isInstalledPWA,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
