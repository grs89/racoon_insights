import type { Metadata } from "next";
import "./globals.css";
import { TRPCProvider } from "@/lib/trpc-provider";
import { ThemeProvider } from "@/lib/theme-provider";
import { Navbar } from "@/components/ui/Navbar";

export const metadata: Metadata = {
  title: "Racoon — Cloud Health & Internet Insights Monitor",
  description: "Real-time service health monitoring for AWS, Azure, Google Cloud, GitHub, GitLab, and Cloudflare",
  icons: {
    icon: "/logo.png",
    apple: "/logo.png",
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark" suppressHydrationWarning>
      <body className="bg-background min-h-screen text-foreground antialiased selection:bg-orange-500 selection:text-white">
        <ThemeProvider>
          <TRPCProvider>
            <div className="flex min-h-screen flex-col">
              <Navbar />
              <main className="flex-1 px-4 py-4 md:px-6">{children}</main>
            </div>
          </TRPCProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
