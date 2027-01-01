"use client";

import { Button } from "@/components/ui/button";
import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type Word } from "./api";

type Queue = {
  word: Word | null;
  intervals: Record<string, number> | null; // seconds, keyed by rating
  counts: { new: number; learning: number; review: number };
};

const ratings = [
  { value: 1, label: "Lại", color: "bg-red-700 hover:bg-red-700/85" },
  { value: 2, label: "Khó", color: "bg-amber-800 hover:bg-amber-800/85" },
  { value: 3, label: "Được", color: "bg-green-800 hover:bg-green-800/85" },
  { value: 4, label: "Dễ", color: "bg-blue-700 hover:bg-blue-700/85" },
];

function formatInterval(seconds: number) {
  const units: [number, string][] = [
    [365 * 86400, "năm"],
    [30 * 86400, "tháng"],
    [86400, "ngày"],
    [3600, "giờ"],
    [60, "phút"],
  ];
  const [size, name] = units.find(([size]) => seconds >= size) ?? [60, "phút"];
  return `${Math.max(1, Math.round(seconds / size))} ${name}`;
}

export default function ReviewPage() {
  const [queue, setQueue] = useState<Queue>();
  const [revealed, setRevealed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    api<Queue>("/review")
      .then((next) => {
        setQueue(next);
        setRevealed(false);
      })
      .catch((err: Error) => setError(err.message));
  }, []);

  async function answer(rating: number) {
    if (!queue?.word || busy) return;
    setBusy(true);
    setError("");
    try {
      setQueue(await api<Queue>(`/review/${queue.word.id}`, "POST", { rating }));
      setRevealed(false);
    } catch (err) {
      setError((err as Error).message);
    }
    setBusy(false);
  }

  // Anki's shortcuts: space shows the answer, 1-4 rate it.
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.repeat || e.ctrlKey || e.metaKey || e.altKey || !queue?.word) return;
      const onControl = e.target instanceof HTMLButtonElement || e.target instanceof HTMLAnchorElement;
      if (!revealed && (e.key === " " || e.key === "Enter") && !onControl) {
        e.preventDefault();
        setRevealed(true);
      } else if (revealed && ["1", "2", "3", "4"].includes(e.key)) {
        answer(Number(e.key));
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  const alert = error && (
    <p role="alert" className="text-destructive">
      {error}
    </p>
  );
  if (!queue) return alert || <p>Đang tải…</p>;

  const { word, counts, intervals } = queue;
  return (
    <div className="flex flex-col gap-6 text-center">
      <p className="flex justify-center gap-4 text-sm text-muted-foreground tabular-nums">
        <span>Mới: {counts.new}</span>
        <span>Đang học: {counts.learning}</span>
        <span>Ôn: {counts.review}</span>
      </p>
      {alert}
      {!word ? (
        <p>
          Hết từ cho hôm nay.{" "}
          <Link href="/words" className="underline">
            Thêm từ mới
          </Link>
        </p>
      ) : (
        <>
          <div className="flex min-h-52 flex-col justify-center gap-4 rounded-xl border bg-card p-6 text-card-foreground break-words">
            <h1 lang="en" className="text-4xl font-semibold">
              {word.term}
            </h1>
            <div aria-live="polite">
              {revealed && (
                <>
                  <p className="text-xl">{word.meaning}</p>
                  {word.example && (
                    <p lang="en" className="mt-2 italic">
                      {word.example}
                    </p>
                  )}
                </>
              )}
            </div>
          </div>
          {!revealed ? (
            <Button onClick={() => setRevealed(true)} className="h-12 text-base">
              Hiện đáp án
            </Button>
          ) : (
            <div className="grid grid-cols-4 gap-2">
              {ratings.map(({ value, label, color }) => (
                <Button
                  key={value}
                  onClick={() => answer(value)}
                  disabled={busy}
                  className={`${color} h-auto flex-col gap-0 py-2 text-white`}
                >
                  <span className="block font-semibold">{label}</span>
                  <span className="block text-xs">{formatInterval(intervals![value])}</span>
                </Button>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
