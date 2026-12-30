"use client";

import { useState } from "react";
import { api, ApiError } from "../api";
import { Field } from "../field";

export default function LoginPage() {
  const [registering, setRegistering] = useState(false);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setFields({});
    try {
      const body = Object.fromEntries(new FormData(e.currentTarget));
      await api(registering ? "/register" : "/login", "POST", body);
      // Full page load on purpose: it discards page state kept from the previous user.
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination
      location.assign("/");
    } catch (err) {
      const invalid = err instanceof ApiError ? err.fields : {};
      setFields(invalid);
      if (Object.keys(invalid).length === 0) setError((err as Error).message);
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">{registering ? "Tạo tài khoản" : "Đăng nhập"}</h1>
      <Field label="Email" name="email" type="email" autoComplete="email" required error={fields.email} />
      <Field
        label="Mật khẩu"
        name="password"
        type="password"
        autoComplete={registering ? "new-password" : "current-password"}
        required
        minLength={8}
        error={fields.password}
      />
      {error && (
        <p role="alert" className="text-red-700 dark:text-red-400">
          {error}
        </p>
      )}
      <button
        disabled={busy}
        className="cursor-pointer rounded-lg bg-foreground py-2 font-semibold text-background disabled:opacity-50"
      >
        {registering ? "Đăng ký" : "Đăng nhập"}
      </button>
      <button
        type="button"
        onClick={() => {
          setRegistering(!registering);
          setFields({});
          setError("");
        }}
        className="cursor-pointer text-sm underline"
      >
        {registering ? "Đã có tài khoản? Đăng nhập" : "Chưa có tài khoản? Đăng ký"}
      </button>
    </form>
  );
}
