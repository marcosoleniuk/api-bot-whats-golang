import { AppShell } from "@/components/app-shell";

// Área autenticada: o AppShell confere a sessão em /auth/me antes de renderizar as páginas.

export default function AppLayout({ children }: { children: React.ReactNode }) {
  return <AppShell>{children}</AppShell>;
}
