"use client";

import { Button } from "@/components/ui/button";
import { useEffect, useState } from "react";
import { api, ApiError, type Word } from "../api";
import { Field } from "../field";

const states = ["Mới", "Đang học", "Ôn tập", "Học lại"];

export default function WordsPage() {
  const [words, setWords] = useState<Word[]>();
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api<Word[]>("/words")
      .then(setWords)
      .catch((err: Error) => setError(err.message));
  }, []);

  async function add(e: React.SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    setError("");
    setFields({});
    try {
      const word = await api<Word>("/words", "POST", Object.fromEntries(new FormData(form)));
      setWords((current) => [word, ...(current ?? [])]);
      form.reset();
      (form.elements.namedItem("term") as HTMLInputElement).focus();
    } catch (err) {
      setError((err as Error).message);
      if (err instanceof ApiError) setFields(err.fields);
    }
    setBusy(false);
  }

  async function remove({ id, term }: Word) {
    if (!confirm(`Xoá “${term}” cùng lịch sử ôn tập?`)) return;
    setError("");
    try {
      await api(`/words/${id}`, "DELETE");
      setWords((current) => current?.filter((w) => w.id !== id));
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <form onSubmit={add} className="flex flex-col gap-3">
        <h1 className="text-2xl font-semibold">Thêm từ</h1>
        <Field label="Từ tiếng Anh" name="term" required maxLength={200} lang="en" error={fields.term} />
        <Field label="Nghĩa" name="meaning" required maxLength={1000} error={fields.meaning} />
        <Field label="Ví dụ (không bắt buộc)" name="example" maxLength={1000} lang="en" error={fields.example} />
        <Button type="submit" disabled={busy}>
          Thêm
        </Button>
      </form>
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      {words && (
        <section>
          <h2 className="font-semibold">Danh sách ({words.length})</h2>
          <ul className="divide-y divide-border">
            {words.map((word) => (
              <li key={word.id} className="flex items-center gap-3 py-3">
                <div className="min-w-0 flex-1 break-words">
                  <p>
                    <span lang="en" className="font-semibold">
                      {word.term}
                    </span>{" "}
                    <span className="text-xs text-muted-foreground">({states[word.state]})</span>
                  </p>
                  <p className="text-sm">{word.meaning}</p>
                </div>
                <Button
                  variant="destructive"
                  onClick={() => remove(word)}
                  aria-label={`Xoá ${word.term}`}
                >
                  Xoá
                </Button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
