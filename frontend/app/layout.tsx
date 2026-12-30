import type { Metadata } from "next";
import { Be_Vietnam_Pro } from "next/font/google";
import { Nav } from "./nav";
import "./globals.css";

const font = Be_Vietnam_Pro({
  variable: "--font-be-vietnam",
  weight: ["400", "600"],
  subsets: ["latin", "vietnamese"],
});

export const metadata: Metadata = {
  title: "Sprout — học từ vựng tiếng Anh",
  description: "Ôn từ vựng tiếng Anh theo lịch lặp lại ngắt quãng",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="vi" className={`${font.variable} antialiased`}>
      <body>
        <div className="mx-auto max-w-xl px-4 pb-10">
          <Nav />
          <main className="pt-6">{children}</main>
        </div>
      </body>
    </html>
  );
}
