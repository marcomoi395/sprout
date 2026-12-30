"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type Word } from "./api";

type Queue = {
  word: Word | null;
  intervals: Record<string, number> | null; // seconds, keyed by rating
  counts: { new: number; learning: number; review: number };
};

const ratings = [
  { value: 1, label: "Lại", color: "bg-red-700" },
  { value: 2, label: "Khó", color: "bg-amber-800" },
  { value: 3, label: "Được", color: "bg-green-800" },
  { value: 4, label: "Dễ", color: "bg-blue-700" },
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
    <p role="alert" className="text-red-700 dark:text-red-400">
      {error}
    </p>
  );
  if (!queue) return alert || <p>Đang tải…</p>;

  const { word, counts, intervals } = queue;
  return (
    <div className="flex flex-col gap-6 text-center">
      <p className="flex justify-center gap-4 text-sm">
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
          <div className="flex min-h-52 flex-col justify-center gap-4 rounded-2xl border border-neutral-300 p-6 break-words dark:border-neutral-700">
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
            <button
              onClick={() => setRevealed(true)}
              className="cursor-pointer rounded-lg bg-foreground py-3 font-semibold text-background"
            >
              Hiện đáp án
            </button>
          ) : (
            <div className="grid grid-cols-4 gap-2">
              {ratings.map(({ value, label, color }) => (
                <button
                  key={value}
                  onClick={() => answer(value)}
                  disabled={busy}
                  className={`${color} cursor-pointer rounded-lg py-2 text-white disabled:opacity-50`}
                >
                  <span className="block font-semibold">{label}</span>
                  <span className="block text-xs">{formatInterval(intervals![value])}</span>
                </button>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
