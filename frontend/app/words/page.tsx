"use client";

import { Button } from "@/components/ui/button";
import { useEffect, useState } from "react";
import { api, ApiError, type Entry, type EntryView } from "../api";
import { Field } from "../field";

export default function EntriesPage() {
  const [entries, setEntries] = useState<EntryView[]>();
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api<EntryView[]>("/entries")
      .then(setEntries)
      .catch((err: Error) => setError(err.message));
  }, []);

  async function add(e: React.SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    setError("");
    setFields({});
    try {
      const values = Object.fromEntries(new FormData(form));
      const entry = await api<Entry>("/entries", "POST", {
        term: values.term,
        translation: values.translation,
        examples: values.example ? [{ text: values.example }] : [],
      });
      setEntries((current) => [{ entry, shared: false }, ...(current ?? [])]);
      form.reset();
      (form.elements.namedItem("term") as HTMLInputElement).focus();
    } catch (err) {
      setError((err as Error).message);
      if (err instanceof ApiError) setFields(err.fields);
    }
    setBusy(false);
  }

  async function remove({ entry, shared }: EntryView) {
    if (shared) return;
    const { id, term } = entry;
    if (!confirm(`Xoá “${term}” cùng lịch sử ôn tập?`)) return;
    setError("");
    try {
      await api(`/entries/${encodeURIComponent(id)}`, "DELETE");
      setEntries((current) => current?.filter((item) => item.entry.id !== id));
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <form onSubmit={add} className="flex flex-col gap-3">
        <h1 className="text-2xl font-semibold">Thêm mục từ</h1>
        <Field label="Từ hoặc cụm từ tiếng Anh" name="term" required maxLength={200} lang="en" error={fields.term} />
        <Field label="Bản dịch" name="translation" required maxLength={1000} error={fields.translation} />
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
      {entries && (
        <section>
          <h2 className="font-semibold">Danh sách ({entries.length})</h2>
          <ul className="divide-y divide-border">
            {entries.map((item) => (
              <li key={item.entry.id} className="flex items-center gap-3 py-3">
                <div className="min-w-0 flex-1 break-words">
                  <p>
                    <span lang="en" className="font-semibold">
                      {item.entry.term}
                    </span>{" "}
                    {item.shared && <span className="text-xs text-muted-foreground">Dùng chung</span>}
                  </p>
                  <p className="text-sm">{item.entry.translation}</p>
                </div>
                {!item.shared && (
                  <Button
                    variant="destructive"
                    onClick={() => remove(item)}
                    aria-label={`Xoá ${item.entry.term}`}
                  >
                    Xoá
                  </Button>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
